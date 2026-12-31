package profile_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"july/internal/config"
	"july/internal/services"
	"july/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ── Profile /overview ───────────────────────────────────────────────

func TestProfileOverview(t *testing.T) {
	t.Run("unauthenticated request redirects to login", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		resp, err := env.Client.Get(env.Server.URL + "/profile")
		require.NoError(t, err)
		defer resp.Body.Close()
		// Redirects to GitHub login (302), which redirects to OAuth provider (307),
		// final response is 200 (OAuth login page).
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("authenticated user sees profile page", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "testuser", "Test User")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "test@example.com", true, true)
		testutil.CreateUserIdentifier(t, env, user.ID, "github", "12345", true, false)
		env.LoginAs(t, "test@example.com")

		resp, err := env.Client.Get(env.Server.URL + "/profile")
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		// i18n translations are lowercase: "account info", "name", "emails", "username"
		testutil.BodyContains(t, resp, "Test User", "testuser", "account info")
	})
}

// ── Profile /settings ───────────────────────────────────────────────

func TestSettingsPage(t *testing.T) {
	t.Run("unauthenticated request redirects to login", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		resp, err := env.Client.Get(env.Server.URL + "/profile/settings")
		require.NoError(t, err)
		defer resp.Body.Close()
		// Redirects to GitHub login (302), which redirects to OAuth provider (307),
		// final response is 200 (the OAuth login page).
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("authenticated user sees settings page", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "testuser", "Test User")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "test@example.com", true, true)
		testutil.CreateUserIdentifier(t, env, user.ID, "github", "12345", true, false)
		env.LoginAs(t, "test@example.com")

		resp, err := env.Client.Get(env.Server.URL + "/profile/settings")
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		testutil.BodyContains(t, resp, "Settings")
	})
}

func TestUpdateSettings(t *testing.T) {
	t.Run("unauthenticated request returns 401", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		resp := testutil.PostJSON(t, env, "/profile/settings", map[string]string{
			"name": "New Name",
		})
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("empty name returns error", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "testuser", "Test User")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "test@example.com", true, true)
		env.LoginAs(t, "test@example.com")

		resp := testutil.PostJSON(t, env, "/profile/settings", map[string]string{
			"name": "",
		})
		require.Equal(t, http.StatusOK, resp.StatusCode)
		testutil.BodyContains(t, resp, "Name cannot be empty")
	})

	t.Run("name over 120 chars returns error", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "testuser", "Test User")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "test@example.com", true, true)
		env.LoginAs(t, "test@example.com")

		longName := ""
		for i := 0; i < 130; i++ {
			longName += "x"
		}
		resp := testutil.PostJSON(t, env, "/profile/settings", map[string]string{
			"name": longName,
		})
		require.Equal(t, http.StatusOK, resp.StatusCode)
		testutil.BodyContains(t, resp, "Name must be 120 characters or fewer")
	})

	t.Run("valid name updates successfully (HTMX, fragment)", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "testuser", "Old Name")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "test@example.com", true, true)
		env.LoginAs(t, "test@example.com")

		// Simulate HTMX form submission with JSON body.
		body := []byte(`{"name":"New Name"}`)
		req, err := http.NewRequest("POST", env.Server.URL+"/profile/settings", bytes.NewReader(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("HX-Request", "true")

		resp, err := env.Client.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		// HTMX fragment shows "success" (lowercase i18n key: profile.saveSuccess)
		testutil.BodyContains(t, resp, "success")
	})

	t.Run("valid name updates successfully (non-HTMX, full page)", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "testuser", "Old Name")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "test@example.com", true, true)
		env.LoginAs(t, "test@example.com")

		resp := testutil.PostJSON(t, env, "/profile/settings", map[string]string{
			"name": "New Name",
		})
		require.Equal(t, http.StatusOK, resp.StatusCode)
		// Non-HTMX renders full page with the form (no success message fragment).
		// The input value shows the newly saved name.
		testutil.BodyContains(t, resp, "Settings", "New Name")
	})

	t.Run("name update persists to database", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "testuser", "Old Name")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "test@example.com", true, true)
		env.LoginAs(t, "test@example.com")

		// Update the name
		resp := testutil.PostJSON(t, env, "/profile/settings", map[string]string{
			"name": "Updated Name",
		})
		require.Equal(t, http.StatusOK, resp.StatusCode)
		resp.Body.Close()

		// Verify the database was updated
		updatedUser, err := env.Queries.GetUserByID(context.Background(), user.ID)
		require.NoError(t, err)
		assert.Equal(t, "Updated Name", updatedUser.Name)

		// Verify the profile overview shows the new name
		resp2, err := env.Client.Get(env.Server.URL + "/profile")
		require.NoError(t, err)
		defer resp2.Body.Close()
		require.Equal(t, http.StatusOK, resp2.StatusCode)
		testutil.BodyContains(t, resp2, "Updated Name")
	})

	t.Run("saved name survives OAuth re-login, unsaved name syncs", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		ctx := context.Background()

		// User with a GitHub identity who saves a local name via settings.
		savedUser := testutil.CreateUser(t, env, "gh-savedname", "Old Name")
		testutil.CreateUserIdentifier(t, env, savedUser.ID, "email", "savedname@example.com", true, true)
		testutil.CreateUserIdentifier(t, env, savedUser.ID, "github", "77777", true, false)
		env.LoginAs(t, "savedname@example.com")

		resp := testutil.PostJSON(t, env, "/profile/settings", map[string]string{
			"name": "My Custom Name",
		})
		require.Equal(t, http.StatusOK, resp.StatusCode)
		resp.Body.Close()

		// User without a saved local name (never overridden).
		plainUser := testutil.CreateUser(t, env, "gh-plainname", "Plain Name")
		testutil.CreateUserIdentifier(t, env, plainUser.ID, "github", "88888", true, false)

		oauthUser := services.OAuthUser{
			Provider:  "github",
			Username:  "gh-savedname",
			ID:        "77777",
			Name:      "GitHub Name",
			AvatarURL: "https://github.com/savedname.png",
			Data:      map[string]any{"access_token": "ghp_test"},
		}

		_, _, err := env.UserService.OAuthLoginOrRegister(ctx, oauthUser)
		require.NoError(t, err)

		gotSaved, err := env.Queries.GetUserByID(ctx, savedUser.ID)
		require.NoError(t, err)
		assert.Equal(t, "My Custom Name", gotSaved.Name, "saved name should survive re-login")
		assert.True(t, gotSaved.NameOverridden)

		oauthPlain := services.OAuthUser{
			Provider:  "github",
			Username:  "gh-plainname",
			ID:        "88888",
			Name:      "GitHub Plain Name",
			AvatarURL: "https://github.com/plainname.png",
			Data:      map[string]any{"access_token": "ghp_test2"},
		}

		_, _, err = env.UserService.OAuthLoginOrRegister(ctx, oauthPlain)
		require.NoError(t, err)

		gotPlain, err := env.Queries.GetUserByID(ctx, plainUser.ID)
		require.NoError(t, err)
		assert.Equal(t, "GitHub Plain Name", gotPlain.Name, "unsaved name should sync from provider")
		assert.False(t, gotPlain.NameOverridden)
	})
}

// ── Profile /webhooks (page shell) ──────────────────────────────────

func TestWebhooksPage(t *testing.T) {
	t.Run("unauthenticated request redirects to login", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		resp, err := env.Client.Get(env.Server.URL + "/profile/webhooks")
		require.NoError(t, err)
		defer resp.Body.Close()
		// Redirects to GitHub login (302), which redirects to OAuth provider (307),
		// final response is 200 (OAuth login page).
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("authenticated user sees webhooks page", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "testuser", "Test User")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "test@example.com", true, true)
		testutil.CreateUserIdentifier(t, env, user.ID, "github", "12345", true, false)
		env.LoginAs(t, "test@example.com")

		resp, err := env.Client.Get(env.Server.URL + "/profile/webhooks")
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		testutil.BodyContains(t, resp, "Webhooks")
	})
}

// ── Profile /webhooks/repos (HTMX endpoint) ────────────────────────

func TestWebhookRepos(t *testing.T) {
	t.Run("unauthenticated request returns 401", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		resp, err := env.Client.Get(env.Server.URL + "/profile/webhooks/repos")
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("logged in without GitHub token returns 401", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "testuser", "Test User")
		// No GitHub identifier / token
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "test@example.com", true, true)
		env.LoginAs(t, "test@example.com")

		resp, err := env.Client.Get(env.Server.URL + "/profile/webhooks/repos")
		require.NoError(t, err)
		defer resp.Body.Close()
		// Handler checks for a GitHub OAuth token and returns 401 when absent.
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("logged in with GitHub token calls GitHub API", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "testuser", "Test User")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "test@example.com", true, true)
		testutil.CreateUserIdentifier(t, env, user.ID, "github", "12345", true, false)
		testutil.CreateGitHubToken(t, env, user.ID, "ghp_testtoken123")
		env.LoginAs(t, "test@example.com")

		resp, err := env.Client.Get(env.Server.URL + "/profile/webhooks/repos")
		require.NoError(t, err)
		defer resp.Body.Close()
		// A fake token returns 401 from the GitHub API, which the handler
		// translates to a 500 server error. The point of this test is to
		// confirm the request passes authentication and reaches the handler.
		// A 401 from our server would mean no token was found.
		assert.NotEqual(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("page parameter accepted", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "testuser", "Test User")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "test@example.com", true, true)
		testutil.CreateUserIdentifier(t, env, user.ID, "github", "12345", true, false)
		testutil.CreateGitHubToken(t, env, user.ID, "ghp_testtoken456")
		env.LoginAs(t, "test@example.com")

		resp, err := env.Client.Get(env.Server.URL + "/profile/webhooks/repos?page=2")
		require.NoError(t, err)
		defer resp.Body.Close()
		// Same as above — fake token → 500 from handler. Not 401 (unauthenticated).
		assert.NotEqual(t, http.StatusUnauthorized, resp.StatusCode)
	})
}

// NOTE: The following endpoints require a stored GitHub OAuth token:
//   POST /profile/webhooks/{repoID}/hooks  (AddWebhook)
//   DELETE /profile/webhooks/{repoID}/hooks/{hookID}  (DeleteWebhook)
//
// These would need a real GitHub token with an actual webhook configured on a repo,
// making them integration tests best suited for CI with a real GitHub repo.

// fakeGitHubAPI serves /user/repos and /repos/{owner}/{repo}/hooks from
// per-test fixtures. A missing hook fixture returns 404, mirroring GitHub's
// behavior for repos the token cannot access. failRepos makes /user/repos
// return 500 to simulate a GitHub-side failure. The returned counter tracks
// /user/repos hits so tests can assert how many scans ran.
func fakeGitHubAPI(t *testing.T, repos []map[string]any, hooks map[string][]map[string]any, failRepos bool) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	var reposHits atomic.Int64
	mux := http.NewServeMux()
	mux.HandleFunc("GET /user/repos", func(w http.ResponseWriter, r *http.Request) {
		reposHits.Add(1)
		if failRepos {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(repos)
	})
	mux.HandleFunc("GET /repos/{owner}/{repo}/hooks", func(w http.ResponseWriter, r *http.Request) {
		key := r.PathValue("owner") + "/" + r.PathValue("repo")
		hw, ok := hooks[key]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(hw)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &reposHits
}

func adminRepo(name, owner string) map[string]any {
	return map[string]any{
		"id":          1,
		"name":        name,
		"owner":       map[string]any{"login": owner},
		"permissions": map[string]any{"admin": true},
	}
}

// julythonWebhookURL matches the default JULY_WEBHOOK_GITHUB config value.
const julythonWebhookURL = "https://julython.org/api/v1/github"

// gateTestEnv builds a test env whose GitHub API points at the fake server
// and whose webhook URL matches the julythonWebhookURL fixture, independent
// of any .env values exported into the test process.
func gateTestEnv(t *testing.T, ghSrv *httptest.Server) *testutil.TestEnv {
	t.Helper()
	return testutil.SetupTestEnvWithOptions(t, func(c *config.Config) {
		c.GitHubAPIBaseURL = ghSrv.URL
		c.Webhooks.GitHub = julythonWebhookURL
	})
}

func noRedirectClient(env *testutil.TestEnv) *http.Client {
	return &http.Client{
		Jar: env.Client.Jar,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func TestDeleteAccountRoute(t *testing.T) {
	t.Run("confirmed deletion anonymizes the user and signs out", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "gh-deletee", "Delete Me")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "deletee@example.com", true, true)
		env.LoginAs(t, "deletee@example.com")

		client := noRedirectClient(env)
		resp, err := client.PostForm(env.Server.URL+"/profile/delete", url.Values{"confirm": {"delete"}})
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusSeeOther, resp.StatusCode)
		assert.Equal(t, "/", resp.Header.Get("Location"))

		got, err := env.Queries.GetUserByID(context.Background(), user.ID)
		require.NoError(t, err)
		assert.False(t, got.IsActive)
		assert.Equal(t, "Deleted account", got.Name)

		ids, err := env.Queries.GetUserIdentifiersByUserID(context.Background(), user.ID)
		require.NoError(t, err)
		assert.Empty(t, ids)

		// The session is destroyed: the profile page now redirects to login.
		resp2, err := client.Get(env.Server.URL + "/profile")
		require.NoError(t, err)
		defer resp2.Body.Close()
		assert.Equal(t, http.StatusFound, resp2.StatusCode)
		assert.Contains(t, resp2.Header.Get("Location"), "/auth/login")
	})

	t.Run("unauthenticated request is rejected", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "gh-anon", "Anon User")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "anon@example.com", true, true)

		resp, err := noRedirectClient(env).PostForm(env.Server.URL+"/profile/delete", url.Values{"confirm": {"delete"}})
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusFound, resp.StatusCode)
		assert.Contains(t, resp.Header.Get("Location"), "/auth/login")

		got, err := env.Queries.GetUserByID(context.Background(), user.ID)
		require.NoError(t, err)
		assert.True(t, got.IsActive)
	})

	t.Run("missing confirmation is rejected", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "gh-noconfirm", "No Confirm")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "noconfirm@example.com", true, true)
		env.LoginAs(t, "noconfirm@example.com")

		resp, err := env.Client.PostForm(env.Server.URL+"/profile/delete", url.Values{})
		require.NoError(t, err)
		body := testutil.DecodeBody(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, body, "Please confirm")

		got, err := env.Queries.GetUserByID(context.Background(), user.ID)
		require.NoError(t, err)
		assert.True(t, got.IsActive)
	})

	t.Run("deletion is blocked while active Julython webhooks exist", func(t *testing.T) {
		ghSrv, _ := fakeGitHubAPI(t,
			[]map[string]any{adminRepo("hooked-repo", "ghuser")},
			map[string][]map[string]any{
				"ghuser/hooked-repo": {
					map[string]any{"id": 10, "active": true, "config": map[string]any{"url": julythonWebhookURL}},
				},
			},
			false,
		)
		env := gateTestEnv(t, ghSrv)
		user := testutil.CreateUser(t, env, "gh-hooked", "Hooked User")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "hooked@example.com", true, true)
		testutil.CreateUserIdentifier(t, env, user.ID, "github", "12345", true, false)
		testutil.CreateGitHubToken(t, env, user.ID, "ghp_fake")
		env.LoginAs(t, "hooked@example.com")

		resp, err := noRedirectClient(env).PostForm(env.Server.URL+"/profile/delete", url.Values{"confirm": {"delete"}})
		require.NoError(t, err)
		body := testutil.DecodeBody(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, body, "webhooks")

		got, err := env.Queries.GetUserByID(context.Background(), user.ID)
		require.NoError(t, err)
		assert.True(t, got.IsActive, "account must not be deleted while webhooks exist")
	})

	t.Run("deletion proceeds when no active Julython webhooks", func(t *testing.T) {
		ghSrv, _ := fakeGitHubAPI(t,
			[]map[string]any{adminRepo("clean-repo", "ghuser")},
			map[string][]map[string]any{
				"ghuser/clean-repo": {
					map[string]any{"id": 11, "active": false, "config": map[string]any{"url": julythonWebhookURL}},
					map[string]any{"id": 12, "active": true, "config": map[string]any{"url": "https://other.example.com/hook"}},
				},
			},
			false,
		)
		env := gateTestEnv(t, ghSrv)
		user := testutil.CreateUser(t, env, "gh-clean", "Clean User")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "clean@example.com", true, true)
		testutil.CreateUserIdentifier(t, env, user.ID, "github", "12345", true, false)
		testutil.CreateGitHubToken(t, env, user.ID, "ghp_fake")
		env.LoginAs(t, "clean@example.com")

		resp, err := noRedirectClient(env).PostForm(env.Server.URL+"/profile/delete", url.Values{"confirm": {"delete"}})
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusSeeOther, resp.StatusCode)

		got, err := env.Queries.GetUserByID(context.Background(), user.ID)
		require.NoError(t, err)
		assert.False(t, got.IsActive)
	})

	t.Run("deletion proceeds when the webhook check fails", func(t *testing.T) {
		ghSrv, _ := fakeGitHubAPI(t, nil, nil, true)
		env := gateTestEnv(t, ghSrv)
		user := testutil.CreateUser(t, env, "gh-checkfail", "Check Fail")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "checkfail@example.com", true, true)
		testutil.CreateUserIdentifier(t, env, user.ID, "github", "12345", true, false)
		testutil.CreateGitHubToken(t, env, user.ID, "ghp_fake")
		env.LoginAs(t, "checkfail@example.com")

		resp, err := noRedirectClient(env).PostForm(env.Server.URL+"/profile/delete", url.Values{"confirm": {"delete"}})
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusSeeOther, resp.StatusCode)

		got, err := env.Queries.GetUserByID(context.Background(), user.ID)
		require.NoError(t, err)
		assert.False(t, got.IsActive)
	})

	t.Run("settings page renders the danger zone card", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "gh-dz", "DZ User")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "dz@example.com", true, true)
		env.LoginAs(t, "dz@example.com")

		resp, err := env.Client.Get(env.Server.URL + "/profile/settings")
		require.NoError(t, err)
		body := testutil.DecodeBody(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, body, "Danger zone")
		assert.Contains(t, body, "/profile/delete")
	})
}

func TestDeleteCheckRoute(t *testing.T) {
	t.Run("unauthenticated request is rejected", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		resp, err := noRedirectClient(env).Get(env.Server.URL + "/profile/delete/check")
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, http.StatusFound, resp.StatusCode)
		assert.Contains(t, resp.Header.Get("Location"), "/auth/login")
	})

	t.Run("blocked state disables the delete button", func(t *testing.T) {
		ghSrv, _ := fakeGitHubAPI(t,
			[]map[string]any{adminRepo("hooked-repo", "ghuser")},
			map[string][]map[string]any{
				"ghuser/hooked-repo": {
					map[string]any{"id": 10, "active": true, "config": map[string]any{"url": julythonWebhookURL}},
				},
			},
			false,
		)
		env := gateTestEnv(t, ghSrv)
		user := testutil.CreateUser(t, env, "gh-checkblocked", "Check Blocked")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "checkblocked@example.com", true, true)
		testutil.CreateUserIdentifier(t, env, user.ID, "github", "12345", true, false)
		testutil.CreateGitHubToken(t, env, user.ID, "ghp_fake")
		env.LoginAs(t, "checkblocked@example.com")

		resp, err := env.Client.Get(env.Server.URL + "/profile/delete/check")
		require.NoError(t, err)
		body := testutil.DecodeBody(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, body, "webhooks")
		assert.Contains(t, body, "disabled")
	})

	t.Run("clear state enables the delete button", func(t *testing.T) {
		ghSrv, _ := fakeGitHubAPI(t,
			[]map[string]any{adminRepo("clean-repo", "ghuser")},
			nil,
			false,
		)
		env := gateTestEnv(t, ghSrv)
		user := testutil.CreateUser(t, env, "gh-checkclear", "Check Clear")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "checkclear@example.com", true, true)
		testutil.CreateUserIdentifier(t, env, user.ID, "github", "12345", true, false)
		testutil.CreateGitHubToken(t, env, user.ID, "ghp_fake")
		env.LoginAs(t, "checkclear@example.com")

		resp, err := env.Client.Get(env.Server.URL + "/profile/delete/check")
		require.NoError(t, err)
		body := testutil.DecodeBody(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.NotContains(t, body, "disabled")
		assert.Contains(t, body, "/profile/delete")
	})

	t.Run("failed state keeps the delete button enabled", func(t *testing.T) {
		ghSrv, _ := fakeGitHubAPI(t, nil, nil, true)
		env := gateTestEnv(t, ghSrv)
		user := testutil.CreateUser(t, env, "gh-checkfail", "Check Fail Route")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "checkfailroute@example.com", true, true)
		testutil.CreateUserIdentifier(t, env, user.ID, "github", "12345", true, false)
		testutil.CreateGitHubToken(t, env, user.ID, "ghp_fake")
		env.LoginAs(t, "checkfailroute@example.com")

		resp, err := env.Client.Get(env.Server.URL + "/profile/delete/check")
		require.NoError(t, err)
		body := testutil.DecodeBody(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, body, "check your repositories")
		assert.NotContains(t, body, "disabled")
	})

	t.Run("users without a GitHub token skip the check", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "gh-notoken", "No Token")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "notoken@example.com", true, true)
		env.LoginAs(t, "notoken@example.com")

		resp, err := env.Client.Get(env.Server.URL + "/profile/delete/check")
		require.NoError(t, err)
		body := testutil.DecodeBody(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.NotContains(t, body, "disabled")
	})

	t.Run("POST trusts the stored check outcome", func(t *testing.T) {
		ghSrv, reposHits := fakeGitHubAPI(t,
			[]map[string]any{adminRepo("hooked-repo", "ghuser")},
			map[string][]map[string]any{
				"ghuser/hooked-repo": {
					map[string]any{"id": 10, "active": true, "config": map[string]any{"url": julythonWebhookURL}},
				},
			},
			false,
		)
		env := gateTestEnv(t, ghSrv)
		user := testutil.CreateUser(t, env, "gh-trust", "Trust User")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "trust@example.com", true, true)
		testutil.CreateUserIdentifier(t, env, user.ID, "github", "12345", true, false)
		testutil.CreateGitHubToken(t, env, user.ID, "ghp_fake")
		env.LoginAs(t, "trust@example.com")

		resp, err := env.Client.Get(env.Server.URL + "/profile/delete/check")
		require.NoError(t, err)
		resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
		afterCheck := reposHits.Load()
		require.Equal(t, int64(1), afterCheck)

		resp2, err := env.Client.PostForm(env.Server.URL+"/profile/delete", url.Values{"confirm": {"delete"}})
		require.NoError(t, err)
		body := testutil.DecodeBody(t, resp2)
		assert.Equal(t, http.StatusOK, resp2.StatusCode)
		assert.Contains(t, body, "webhooks")
		assert.Equal(t, afterCheck, reposHits.Load(), "POST must trust the stored check outcome without re-scanning")

		got, err := env.Queries.GetUserByID(context.Background(), user.ID)
		require.NoError(t, err)
		assert.True(t, got.IsActive)
	})
}
