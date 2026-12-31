package profile

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"july/internal/auth"
	"july/internal/components/layout"
	"july/internal/services"
)

type profileHandler struct {
	users         *services.UserService
	session       *scs.SessionManager
	webhookURL    string // e.g. "https://julython.org/webhooks/github"
	githubBaseURL string // GitHub API base URL override; empty means production
}

// Register mounts all profile routes on the given mux.
func Register(mux *http.ServeMux, users *services.UserService, session *scs.SessionManager, webhookURL string, githubBaseURL string) {
	h := &profileHandler{users: users, session: session, webhookURL: webhookURL, githubBaseURL: githubBaseURL}
	mux.HandleFunc("GET /profile", h.Overview)
	mux.HandleFunc("GET /profile/webhooks", h.Webhooks)
	mux.HandleFunc("GET /profile/webhooks/repos", h.WebhookRepos)
	mux.HandleFunc("POST /profile/webhooks/{repoID}/hooks", h.AddWebhook)
	mux.HandleFunc("DELETE /profile/webhooks/{repoID}/hooks/{hookID}", h.DeleteWebhook)
	mux.HandleFunc("GET /profile/settings", h.Settings)
	mux.HandleFunc("POST /profile/settings", h.UpdateSettings)
	mux.HandleFunc("GET /profile/delete/check", h.DeleteCheck)
	mux.HandleFunc("POST /profile/delete", h.DeleteAccount)
}

// -----------------------------------------------------------------------
// Overview
// -----------------------------------------------------------------------

func (h *profileHandler) Overview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sess := auth.UserFromContext(ctx)
	if sess == nil {
		http.Redirect(w, r, "/auth/login/github", http.StatusFound)
		return
	}

	emails, _ := h.users.GetVerifiedEmails(ctx, sess.ID)

	layout := h.layout(r, "Profile")
	data := OverviewData{
		Username:  sess.Username,
		Name:      sess.Name,
		AvatarURL: sess.AvatarURL,
		Emails:    emails,
	}
	OverviewPage(layout, data).Render(ctx, w)
}

// -----------------------------------------------------------------------
// Webhooks — page shell
// -----------------------------------------------------------------------

func (h *profileHandler) Webhooks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if auth.UserFromContext(ctx) == nil {
		http.Redirect(w, r, "/auth/login/github", http.StatusFound)
		return
	}
	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			page = n
		}
	}

	WebhooksPage(h.layout(r, "Webhooks"), page).Render(ctx, w)
}

// -----------------------------------------------------------------------
// Webhooks — async repo list (HTMX target)
// -----------------------------------------------------------------------

const webhookReposPerPage = 10

func (h *profileHandler) WebhookRepos(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sess := auth.UserFromContext(ctx)
	if sess == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	token, err := h.users.GetOAuthToken(ctx, sess.ID, services.IdentifierGitHub)
	if err != nil {
		http.Error(w, "no GitHub token", http.StatusUnauthorized)
		return
	}

	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			page = n
		}
	}

	gh := h.githubService(token)
	ghRepos, err := gh.ListRepos(ctx, true, webhookReposPerPage+1, page)
	if err != nil {
		log.Ctx(ctx).Error().Err(err).Msg("list github repos")
		http.Error(w, "failed to list repos", http.StatusInternalServerError)
		return
	}

	hasMore := len(ghRepos) > webhookReposPerPage
	if hasMore {
		ghRepos = ghRepos[:webhookReposPerPage]
	}

	repos := make([]services.RepoWithWebhook, len(ghRepos))
	for i, gr := range ghRepos {
		rw := services.RepoWithWebhook{GitHubRepo: gr}
		if wh := activeJulythonWebhook(gr.Webhooks, h.webhookURL); wh != nil {
			rw.HasWebhook = true
			rw.WebhookID = wh.ID
		}
		repos[i] = rw
	}

	WebhookRepoList(repos, h.webhookURL, page, hasMore).Render(ctx, w)
}

// activeJulythonWebhook returns the first webhook that points at Julython
// and is active, or nil when none matches.
func activeJulythonWebhook(webhooks []services.GitHubWebhook, webhookURL string) *services.GitHubWebhook {
	for i := range webhooks {
		if webhooks[i].Active && strings.HasPrefix(webhooks[i].Config.URL, webhookURL) {
			return &webhooks[i]
		}
	}
	return nil
}

// githubService builds a GitHub API client honoring the configured base URL
// override (empty means the production API).
func (h *profileHandler) githubService(token string) *services.GitHubService {
	return services.NewGitHubServiceWithBaseURL(token, h.githubBaseURL)
}

const (
	webhookGatePerPage  = 100
	webhookGateMaxPages = 10

	sessionKeyDeleteCheck = "delete_check"
	deleteCheckTTL        = 5 * time.Minute
	webhookGateDeadline   = 10 * time.Second
)

// deleteCheckResult is the stored outcome of a webhook pre-check, persisted
// in the user's session so POST /profile/delete can trust it instead of
// re-scanning GitHub.
type deleteCheckResult struct {
	Status DeleteCheckState `json:"status"`
	Count  int              `json:"count"`
	At     time.Time        `json:"at"`
}

// activeWebhookRepoCount counts the user's repositories that have an active
// Julython webhook. ok is false when the check could not complete (GitHub
// unreachable or token invalid); callers should proceed in that case.
func (h *profileHandler) activeWebhookRepoCount(ctx context.Context, token string) (count int, ok bool) {
	gh := h.githubService(token)
	for page := 1; page <= webhookGateMaxPages; page++ {
		repos, err := gh.ListRepos(ctx, true, webhookGatePerPage, page)
		if err != nil {
			return 0, false
		}
		for i := range repos {
			if activeJulythonWebhook(repos[i].Webhooks, h.webhookURL) != nil {
				count++
			}
		}
		if len(repos) < webhookGatePerPage {
			return count, true
		}
	}
	return count, true
}

// -----------------------------------------------------------------------
// Webhooks — add
// -----------------------------------------------------------------------

func (h *profileHandler) AddWebhook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sess := auth.UserFromContext(ctx)
	if sess == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	repoID, err := strconv.Atoi(r.PathValue("repoID"))
	if err != nil {
		http.Error(w, "bad repo id", http.StatusBadRequest)
		return
	}

	owner := r.FormValue("owner")
	repo := r.FormValue("repo")
	if owner == "" || repo == "" {
		http.Error(w, "missing owner/repo", http.StatusBadRequest)
		return
	}

	token, err := h.users.GetOAuthToken(ctx, sess.ID, services.IdentifierGitHub)
	if err != nil {
		http.Error(w, "no GitHub token", http.StatusUnauthorized)
		return
	}

	gh := h.githubService(token)

	wh, err := gh.CreateWebhook(ctx, owner, repo, h.webhookURL, []string{"push"})
	if err != nil {
		log.Ctx(ctx).Error().Err(err).Str("repo", fmt.Sprintf("%s/%s", owner, repo)).Msg("create webhook")
		http.Error(w, "failed to add webhook", http.StatusInternalServerError)
		return
	}

	// Re-fetch repo details so we can return an updated row.
	repos, _ := gh.ListRepos(ctx, false, 100, 1)
	for _, gr := range repos {
		if gr.ID == repoID {
			rw := services.RepoWithWebhook{
				GitHubRepo: gr,
				HasWebhook: true,
				WebhookID:  wh.ID,
			}
			WebhookRepoRow(rw, h.webhookURL).Render(ctx, w)
			return
		}
	}

	// Fallback: just signal success with a minimal row.
	http.Error(w, "webhook created but repo not found in list", http.StatusOK)
}

// -----------------------------------------------------------------------
// Webhooks — delete
// -----------------------------------------------------------------------

func (h *profileHandler) DeleteWebhook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sess := auth.UserFromContext(ctx)
	if sess == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	repoID, err := strconv.Atoi(r.PathValue("repoID"))
	if err != nil {
		http.Error(w, "bad repo id", http.StatusBadRequest)
		return
	}
	hookID, err := strconv.Atoi(r.PathValue("hookID"))
	if err != nil {
		http.Error(w, "bad hook id", http.StatusBadRequest)
		return
	}

	token, err := h.users.GetOAuthToken(ctx, sess.ID, services.IdentifierGitHub)
	if err != nil {
		http.Error(w, "no GitHub token", http.StatusUnauthorized)
		return
	}

	gh := h.githubService(token)

	// Find the repo so we have owner/name for the API call.
	repos, err := gh.ListRepos(ctx, false, 100, 1)
	if err != nil {
		http.Error(w, "failed to list repos", http.StatusInternalServerError)
		return
	}

	for _, gr := range repos {
		if gr.ID != repoID {
			continue
		}
		if err := gh.DeleteWebhook(ctx, gr.Owner.Login, gr.Name, hookID); err != nil {
			log.Ctx(ctx).Error().Err(err).Msg("delete webhook")
			http.Error(w, "failed to delete webhook", http.StatusInternalServerError)
			return
		}
		rw := services.RepoWithWebhook{GitHubRepo: gr}
		WebhookRepoRow(rw, h.webhookURL).Render(ctx, w)
		return
	}

	http.Error(w, "repo not found", http.StatusNotFound)
}

// -----------------------------------------------------------------------
// Settings — GET
// -----------------------------------------------------------------------

func (h *profileHandler) Settings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sess := auth.UserFromContext(ctx)
	if sess == nil {
		http.Redirect(w, r, "/auth/login/github", http.StatusFound)
		return
	}
	SettingsPage(h.layout(r, "Settings"), SettingsData{
		Name: sess.Name,
	}).Render(ctx, w)
}

// -----------------------------------------------------------------------
// Settings — POST (works plain or via HTMX)
// -----------------------------------------------------------------------

func (h *profileHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sess := auth.UserFromContext(ctx)
	if sess == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// Support both form-encoded and JSON bodies.
	name, errMsg := settingsNameFromRequest(r)

	data := SettingsData{Name: name}

	if errMsg != "" {
		data.Error = errMsg
	} else {
		userID, err := uuid.Parse(sess.ID.String())
		if err == nil {
			_, err = h.users.UpdateProfile(ctx, userID, name)
		}
		if err != nil {
			log.Ctx(ctx).Error().Err(err).Msg("update profile")
			data.Error = "Failed to save. Please try again."
		} else {
			sess.Name = name
			// Update the session user object so the new name persists
			h.session.Put(ctx, auth.SessionKeyUser, *sess)
			data.Success = true
		}
	}

	isHTMX := r.Header.Get("HX-Request") == "true"
	if isHTMX {
		// Return just the form fragment so HTMX can swap it.
		w.Header().Set("Content-Type", "text/html")
		SettingsFormFragment(data).Render(ctx, w)
		return
	}

	SettingsPage(h.layout(r, "Settings"), data).Render(ctx, w)
}

// -----------------------------------------------------------------------
// Account deletion — POST /profile/delete
// -----------------------------------------------------------------------

func (h *profileHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sess := auth.UserFromContext(ctx)
	if sess == nil {
		http.Redirect(w, r, "/auth/login/github", http.StatusFound)
		return
	}

	data := SettingsData{Name: sess.Name}
	fail := func(msg string) {
		data.DeleteError = msg
		SettingsPage(h.layout(r, "Settings"), data).Render(ctx, w)
	}

	if err := r.ParseForm(); err != nil {
		fail("Invalid form data.")
		return
	}
	if r.FormValue("confirm") != "delete" {
		fail("Please confirm you want to delete your account.")
		return
	}

	// Webhook gate: block deletion while the user still has repos with
	// active Julython webhooks. Trust a fresh outcome from the settings-page
	// background check; otherwise scan synchronously under a deadline. If
	// the check cannot complete, proceed.
	blocked, count := false, 0
	if result, ok := h.freshDeleteCheck(ctx); ok {
		blocked = result.Status == DeleteCheckBlocked
		count = result.Count
	} else if token, err := h.users.GetOAuthToken(ctx, sess.ID, services.IdentifierGitHub); err == nil {
		scanCtx, cancel := context.WithTimeout(ctx, webhookGateDeadline)
		defer cancel()
		n, scanOK := h.activeWebhookRepoCount(scanCtx, token)
		if !scanOK {
			log.Ctx(ctx).Warn().Msg("webhook pre-check could not complete; proceeding with account deletion")
		} else {
			blocked, count = n > 0, n
		}
	}
	if blocked {
		fail(fmt.Sprintf(
			"You have active Julython webhooks on %d of your repositories. Remove them from the webhooks page before deleting your account.",
			count,
		))
		return
	}

	if err := h.users.DeleteAccount(ctx, sess.ID); err != nil {
		log.Ctx(ctx).Error().Err(err).Msg("delete account")
		fail("Failed to delete your account. Please try again.")
		return
	}

	log.Ctx(ctx).Info().Str("user_id", sess.ID.String()).Msg("account deleted")
	_ = h.session.Destroy(ctx)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// -----------------------------------------------------------------------
// Background repository check — GET /profile/delete/check
// -----------------------------------------------------------------------

// DeleteCheck runs the webhook pre-check in the background for the settings
// page, stores the outcome in the session, and returns the HTMX fragment
// that gates the delete button.
func (h *profileHandler) DeleteCheck(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	sess := auth.UserFromContext(ctx)
	if sess == nil {
		http.Redirect(w, r, "/auth/login/github", http.StatusFound)
		return
	}

	result := h.runDeleteCheck(ctx, sess.ID)
	h.storeDeleteCheck(ctx, result)

	DeleteCheckFragment(result.Status).Render(ctx, w)
}

// runDeleteCheck maps the gate scan to a stored outcome. Users without a
// GitHub token skip the scan: webhooks can only exist if one was used.
func (h *profileHandler) runDeleteCheck(ctx context.Context, userID uuid.UUID) deleteCheckResult {
	result := deleteCheckResult{Status: DeleteCheckClear, At: time.Now()}

	token, err := h.users.GetOAuthToken(ctx, userID, services.IdentifierGitHub)
	if err != nil {
		return result
	}

	scanCtx, cancel := context.WithTimeout(ctx, webhookGateDeadline)
	defer cancel()
	count, ok := h.activeWebhookRepoCount(scanCtx, token)
	switch {
	case !ok:
		result.Status = DeleteCheckFailed
	case count > 0:
		result.Status = DeleteCheckBlocked
		result.Count = count
	}
	return result
}

func (h *profileHandler) storeDeleteCheck(ctx context.Context, result deleteCheckResult) {
	data, err := json.Marshal(result)
	if err != nil {
		return
	}
	h.session.Put(ctx, sessionKeyDeleteCheck, string(data))
}

// freshDeleteCheck returns the stored check outcome when it is younger than
// deleteCheckTTL.
func (h *profileHandler) freshDeleteCheck(ctx context.Context) (deleteCheckResult, bool) {
	raw := h.session.GetString(ctx, sessionKeyDeleteCheck)
	if raw == "" {
		return deleteCheckResult{}, false
	}
	var result deleteCheckResult
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return deleteCheckResult{}, false
	}
	if time.Since(result.At) > deleteCheckTTL {
		return deleteCheckResult{}, false
	}
	return result, true
}

// -----------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------

func (h *profileHandler) layout(r *http.Request, title string) layout.LayoutData {
	return layout.LayoutData{
		Title:       title,
		CurrentPath: r.URL.Path,
		User:        layout.UserInfoFromContext(r),
	}
}

func settingsNameFromRequest(r *http.Request) (name, errMsg string) {
	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") {
		var body struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			return "", "Invalid request body."
		}
		name = strings.TrimSpace(body.Name)
	} else {
		if err := r.ParseForm(); err != nil {
			return "", "Invalid form data."
		}
		name = strings.TrimSpace(r.FormValue("name"))
	}

	if name == "" {
		return name, "Name cannot be empty."
	}
	if len(name) > 120 {
		return name, "Name must be 120 characters or fewer."
	}
	return name, ""
}
