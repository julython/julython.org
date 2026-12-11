//go:build e2e

// Package e2e runs end-to-end tests against the real server binary built
// from source. Infrastructure is containerized: Postgres comes from
// testcontainers (shared with the unit-test harness) and a WireMock
// container stands in for the GitHub API via the GITHUB_API_BASE_URL
// config setting.
package e2e

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"golang.org/x/crypto/bcrypt"

	"july/internal/db"
	"july/internal/services"
	"july/internal/testutil"
)

const (
	e2eWebhookURL = "https://julython.org/api/v1/github"
	e2eRepoOwner  = "ghuser"
	e2eRepoName   = "e2e-repo"
	e2eRepoID     = 42
	e2eHookID     = 1
	e2eEmail      = "e2e-delete@example.com"
)

func TestAccountDeletionEndToEnd(t *testing.T) {
	ctx := context.Background()

	connStr, err := testutil.SharedConnStr(ctx)
	require.NoError(t, err)

	pool, err := pgxpool.New(ctx, connStr)
	require.NoError(t, err)
	t.Cleanup(func() { pool.Close() })
	queries := db.New(pool)

	ghBaseURL := startGitHubDouble(t, ctx)

	encKey := make([]byte, 32)
	_, err = rand.Read(encKey)
	require.NoError(t, err)

	app := startApp(t, connStr, ghBaseURL, hex.EncodeToString(encKey))

	user := createE2EUser(t, queries, encKey)
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	testutil.LoginAsURL(t, client, app.baseURL, e2eEmail)

	t.Run("webhook added through the app", func(t *testing.T) {
		resp := postForm(t, client,
			fmt.Sprintf("%s/profile/webhooks/%d/hooks", app.baseURL, e2eRepoID),
			url.Values{"owner": {e2eRepoOwner}, "repo": {e2eRepoName}})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("deletion blocked while webhook active", func(t *testing.T) {
		resp := postForm(t, client, app.baseURL+"/profile/delete", url.Values{"confirm": {"delete"}})
		body := testutil.DecodeBody(t, resp)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, body, "webhooks")

		got := getUser(t, queries, user.ID)
		assert.True(t, got.IsActive, "account must survive the blocked deletion")
	})

	t.Run("webhook removed through the app", func(t *testing.T) {
		resp := doDelete(t, client,
			fmt.Sprintf("%s/profile/webhooks/%d/hooks/%d", app.baseURL, e2eRepoID, e2eHookID))
		defer resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("deletion proceeds after webhook removed", func(t *testing.T) {
		resp := postForm(t, client, app.baseURL+"/profile/delete", url.Values{"confirm": {"delete"}})
		defer resp.Body.Close()
		assert.Equal(t, http.StatusSeeOther, resp.StatusCode)
		assert.Equal(t, "/", resp.Header.Get("Location"))

		got := getUser(t, queries, user.ID)
		assert.False(t, got.IsActive)
		assert.Equal(t, "Deleted account", got.Name)

		ids, err := queries.GetUserIdentifiersByUserID(ctx, user.ID)
		require.NoError(t, err)
		assert.Empty(t, ids)
	})

	t.Run("deleted account cannot sign in", func(t *testing.T) {
		jar, err := cookiejar.New(nil)
		require.NoError(t, err)
		noFollow := &http.Client{
			Jar:           jar,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}

		resp, err := noFollow.Get(app.baseURL + "/auth/login/password")
		require.NoError(t, err)
		resp.Body.Close()
		require.Equal(t, http.StatusTemporaryRedirect, resp.StatusCode)
		loc, err := url.Parse(resp.Header.Get("Location"))
		require.NoError(t, err)

		code := base64.StdEncoding.EncodeToString([]byte(e2eEmail + ":" + testutil.TestPassword))
		callback := fmt.Sprintf("%s/auth/callback?code=%s&state=%s",
			app.baseURL, url.QueryEscape(code), url.QueryEscape(loc.Query().Get("state")))
		resp2, err := noFollow.Get(callback)
		require.NoError(t, err)
		resp2.Body.Close()

		// Whatever the callback returns, the deleted account must not end
		// up signed in: the profile page still redirects to login.
		resp3, err := noFollow.Get(app.baseURL + "/profile")
		require.NoError(t, err)
		resp3.Body.Close()
		assert.Equal(t, http.StatusFound, resp3.StatusCode)
		assert.Contains(t, resp3.Header.Get("Location"), "/auth/login")
	})
}

func startGitHubDouble(t *testing.T, ctx context.Context) string {
	t.Helper()
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "wiremock/wiremock:3.13.2",
			ExposedPorts: []string{"8080/tcp"},
			WaitingFor:   wait.ForListeningPort("8080/tcp"),
		},
		Started: true,
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	host, err := container.Host(ctx)
	require.NoError(t, err)
	port, err := container.MappedPort(ctx, "8080")
	require.NoError(t, err)

	baseURL := fmt.Sprintf("http://%s:%s", host, port.Port())
	configureGitHubStubs(t, baseURL)
	return baseURL
}

func hookBody() []map[string]any {
	return []map[string]any{
		{"id": e2eHookID, "active": true, "config": map[string]any{"url": e2eWebhookURL}},
	}
}

// configureGitHubStubs programs the WireMock container through its admin
// API. The webhook scenario starts empty; the app's own create/delete
// webhook calls transition it, so the deletion gate sees real state.
func configureGitHubStubs(t *testing.T, baseURL string) {
	t.Helper()
	hooksPath := fmt.Sprintf("/repos/%s/%s/hooks", e2eRepoOwner, e2eRepoName)
	jsonHeader := map[string]string{"Content-Type": "application/json"}
	mappings := []map[string]any{
		{
			"request":  map[string]any{"method": "GET", "urlPath": "/user/repos"},
			"response": map[string]any{"status": 200, "headers": jsonHeader, "jsonBody": []map[string]any{
				{"id": e2eRepoID, "name": e2eRepoName, "full_name": e2eRepoOwner + "/" + e2eRepoName,
					"owner":       map[string]any{"login": e2eRepoOwner},
					"permissions": map[string]any{"admin": true}},
			}},
		},
		{
			"request":               map[string]any{"method": "GET", "urlPath": hooksPath},
			"response":              map[string]any{"status": 200, "headers": jsonHeader, "jsonBody": []map[string]any{}},
			"scenarioName":          "webhooks",
			"requiredScenarioState": "Started",
		},
		{
			"request":               map[string]any{"method": "GET", "urlPath": hooksPath},
			"response":              map[string]any{"status": 200, "headers": jsonHeader, "jsonBody": hookBody()},
			"scenarioName":          "webhooks",
			"requiredScenarioState": "has-webhook",
		},
		{
			"request":          map[string]any{"method": "POST", "urlPath": hooksPath},
			"response":         map[string]any{"status": 201, "headers": jsonHeader, "jsonBody": hookBody()[0]},
			"scenarioName":     "webhooks",
			"newScenarioState": "has-webhook",
		},
		{
			"request":          map[string]any{"method": "DELETE", "urlPath": fmt.Sprintf("%s/%d", hooksPath, e2eHookID)},
			"response":         map[string]any{"status": 204},
			"scenarioName":     "webhooks",
			"newScenarioState": "Started",
		},
	}
	for _, mapping := range mappings {
		payload, err := json.Marshal(mapping)
		require.NoError(t, err)
		resp, err := http.Post(baseURL+"/__admin/mappings", "application/json", bytes.NewReader(payload))
		require.NoError(t, err)
		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, resp.StatusCode, "wiremock admin rejected mapping %v: %s", mapping["request"], respBody)
	}
}

type runningApp struct {
	baseURL string
	cmd     *exec.Cmd
	logs    *bytes.Buffer
}

func startApp(t *testing.T, connStr, ghBaseURL, encKeyHex string) *runningApp {
	t.Helper()

	u, err := url.Parse(connStr)
	require.NoError(t, err)
	password, _ := u.User.Password()

	port := reservePort(t)
	app := &runningApp{
		baseURL: fmt.Sprintf("http://127.0.0.1:%d", port),
		logs:    &bytes.Buffer{},
	}

	cmd := exec.Command(buildServer(t))
	cmd.Dir = t.TempDir()
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + os.Getenv("HOME"),
		"JULY_ENV=development",
		"JULY_SERVER_HOST=127.0.0.1",
		fmt.Sprintf("JULY_SERVER_PORT=%d", port),
		"JULY_DATABASE_HOST=" + u.Hostname(),
		"JULY_DATABASE_PORT=" + u.Port(),
		"JULY_DATABASE_USER=" + u.User.Username(),
		"JULY_DATABASE_PASSWORD=" + password,
		"JULY_DATABASE_NAME=" + strings.TrimPrefix(u.Path, "/"),
		"JULY_DATABASE_SSLMODE=disable",
		"JULY_DATABASE_ENC_KEY=" + encKeyHex,
		"JULY_OAUTH_PASSWORD_ENABLED=true",
		"GITHUB_API_BASE_URL=" + ghBaseURL,
	}
	cmd.Stdout = app.logs
	cmd.Stderr = app.logs
	app.cmd = cmd
	require.NoError(t, cmd.Start())

	t.Cleanup(func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		_ = cmd.Wait()
		if t.Failed() {
			t.Logf("server logs:\n%s", app.logs.String())
		}
	})

	waitForReady(t, app.baseURL)
	return app
}

func buildServer(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)
	bin := filepath.Join(t.TempDir(), "july-server")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/server")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "go build failed:\n%s", out)
	return bin
}

func reservePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := l.Addr().(*net.TCPAddr).Port
	require.NoError(t, l.Close())
	return port
}

func waitForReady(t *testing.T, baseURL string) {
	t.Helper()
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := client.Get(baseURL + "/")
		if err == nil {
			resp.Body.Close()
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	t.Fatalf("server did not become ready at %s", baseURL)
}

func createE2EUser(t *testing.T, queries *db.Queries, encKey []byte) db.User {
	t.Helper()
	ctx := context.Background()

	user, err := queries.CreateUser(ctx, db.CreateUserParams{
		ID:       db.NewID(),
		Name:     "E2E Deletee",
		Username: "gh-e2edelete",
		Role:     "user",
	})
	require.NoError(t, err)

	hash, err := bcrypt.GenerateFromPassword([]byte(testutil.TestPassword), bcrypt.MinCost)
	require.NoError(t, err)
	emailData, err := json.Marshal(map[string]string{"password_hash": string(hash)})
	require.NoError(t, err)
	_, err = queries.UpsertUserIdentifier(ctx, db.UpsertUserIdentifierParams{
		Value:     "email:" + e2eEmail,
		Type:      "email",
		UserID:    user.ID,
		Verified:  true,
		IsPrimary: true,
		Data:      emailData,
	})
	require.NoError(t, err)

	token, err := services.Encrypt(encKey, "ghp_e2e_token")
	require.NoError(t, err)
	ghData, err := json.Marshal(map[string]any{"access_token": token})
	require.NoError(t, err)
	_, err = queries.UpsertUserIdentifier(ctx, db.UpsertUserIdentifierParams{
		Value:    "github:12345",
		Type:     "github",
		UserID:   user.ID,
		Verified: true,
		Data:     ghData,
	})
	require.NoError(t, err)

	return user
}

func getUser(t *testing.T, queries *db.Queries, id uuid.UUID) db.User {
	t.Helper()
	user, err := queries.GetUserByID(context.Background(), id)
	require.NoError(t, err)
	return user
}

func postForm(t *testing.T, client *http.Client, target string, form url.Values) *http.Response {
	t.Helper()
	resp, err := client.PostForm(target, form)
	require.NoError(t, err)
	return resp
}

func doDelete(t *testing.T, client *http.Client, target string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodDelete, target, nil)
	require.NoError(t, err)
	resp, err := client.Do(req)
	require.NoError(t, err)
	return resp
}