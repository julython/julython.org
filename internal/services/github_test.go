package services

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewGitHubServiceBaseURL(t *testing.T) {
	assert.Equal(t, githubAPIBase, NewGitHubService("token").baseURL)
	assert.Equal(t, githubAPIBase, NewGitHubServiceWithBaseURL("token", "").baseURL)
	assert.Equal(t, "https://github.example.test", NewGitHubServiceWithBaseURL("token", "https://github.example.test").baseURL)
}

// fakeGitHubAPI serves /user/repos and /repos/{owner}/{repo}/hooks from
// per-test fixtures. Missing hook fixtures return 404, mirroring GitHub's
// behavior for repos the token cannot access.
func fakeGitHubAPI(t *testing.T, repos []map[string]any, hooks map[string][]map[string]any, reposStatus int) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /user/repos", func(w http.ResponseWriter, r *http.Request) {
		if reposStatus != http.StatusOK {
			w.WriteHeader(reposStatus)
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
	return srv
}

func TestListReposFiltersNonAdminRepos(t *testing.T) {
	srv := fakeGitHubAPI(t, []map[string]any{
		{"id": 1, "name": "admin-repo", "owner": map[string]any{"login": "octo"}, "permissions": map[string]any{"admin": true}},
		{"id": 2, "name": "read-only-repo", "owner": map[string]any{"login": "octo"}, "permissions": map[string]any{"admin": false}},
	}, nil, http.StatusOK)

	gh := NewGitHubServiceWithBaseURL("token", srv.URL)
	repos, err := gh.ListRepos(context.Background(), false, 100, 1)
	require.NoError(t, err)
	require.Len(t, repos, 1)
	assert.Equal(t, "admin-repo", repos[0].Name)
}

func TestListReposIncludeWebhooks(t *testing.T) {
	srv := fakeGitHubAPI(t, []map[string]any{
		{"id": 1, "name": "hooked", "owner": map[string]any{"login": "octo"}, "permissions": map[string]any{"admin": true}},
	}, map[string][]map[string]any{
		"octo/hooked": {
			{"id": 10, "active": true, "config": map[string]any{"url": "https://julython.org/api/v1/github"}},
			{"id": 11, "active": false, "config": map[string]any{"url": "https://julython.org/api/v1/github"}},
		},
	}, http.StatusOK)

	gh := NewGitHubServiceWithBaseURL("token", srv.URL)
	repos, err := gh.ListRepos(context.Background(), true, 100, 1)
	require.NoError(t, err)
	require.Len(t, repos, 1)
	require.Len(t, repos[0].Webhooks, 2)
	assert.True(t, repos[0].Webhooks[0].Active)
	assert.False(t, repos[0].Webhooks[1].Active)
	assert.Equal(t, "https://julython.org/api/v1/github", repos[0].Webhooks[0].Config.URL)
}

func TestGetRepoWebhooksNotFoundReturnsNil(t *testing.T) {
	srv := fakeGitHubAPI(t, nil, nil, http.StatusOK)

	gh := NewGitHubServiceWithBaseURL("token", srv.URL)
	hooks, err := gh.GetRepoWebhooks(context.Background(), "octo", "no-access")
	require.NoError(t, err)
	assert.Nil(t, hooks)
}

func TestListReposPropagatesAPIError(t *testing.T) {
	srv := fakeGitHubAPI(t, nil, nil, http.StatusInternalServerError)

	gh := NewGitHubServiceWithBaseURL("token", srv.URL)
	_, err := gh.ListRepos(context.Background(), false, 100, 1)
	require.Error(t, err)
}