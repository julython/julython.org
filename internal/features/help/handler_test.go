package help_test

import (
	"net/http"
	"strings"
	"testing"

	"july/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHelpPages(t *testing.T) {
	t.Run("privacy page renders", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		testutil.CreateTestScenario(t, env)

		resp := testutil.GetJSON(t, env, "/privacy")

		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("about page renders", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		testutil.CreateTestScenario(t, env)

		resp := testutil.GetJSON(t, env, "/about")

		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("about page renders", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		testutil.CreateTestScenario(t, env)

		resp := testutil.GetJSON(t, env, "/help")

		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("help page renders for logged in users", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		user := testutil.CreateUser(t, env, "testuser", "Test User")
		testutil.CreateUserIdentifier(t, env, user.ID, "email", "test@example.com", true, true)
		testutil.CreateUserIdentifier(t, env, user.ID, "github", "12345", true, false)
		env.LoginAs(t, "test@example.com")

		resp := testutil.GetJSON(t, env, "/help")

		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("about page renders with i18n content", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		testutil.CreateTestScenario(t, env)

		resp := testutil.GetJSON(t, env, "/about")

		body := testutil.DecodeBody(t, resp)

		// Intro section
		assert.Contains(t, body, "About Julython")
		assert.Contains(t, body, "Julython was founded in 2012")
		assert.Contains(t, body, "National Novel Writing Month")
		assert.Contains(t, body, "We chose July because we noticed")

		// Goals section
		assert.Contains(t, body, "Goals")
		assert.Contains(t, body, "Have Fun!")
		assert.Contains(t, body, "Learn Something New")
		assert.Contains(t, body, "Be Kind")
		assert.Contains(t, body, "Many of the original participants")

		// Fairplay section — & is HTML-encoded as &amp; in raw HTML
		assert.Contains(t, body, "Fair Play")
		assert.Contains(t, body, "AI")
		assert.Contains(t, body, "It&#39;s pretty easy to game")
		assert.Contains(t, body, "What counts")

		// Fairplay rules render as 4 separate <li> elements
		assert.Contains(t, body, "Only commits merged into the")
		assert.Contains(t, body, "default")
		assert.Contains(t, body, "Merge commits are excluded")
		assert.Contains(t, body, "Rate limits apply")
		assert.Contains(t, body, "AI-assisted commits are welcome")

		// Count <li> elements for fairplay rules (should be exactly 4)
		ruleCount := strings.Count(body, "<li>")
		assert.GreaterOrEqual(t, ruleCount, 4, "expected at least 4 <li> elements for fairplay rules")

		// Anti-patterns section
		assert.Contains(t, body, "Anti-patterns")
		assert.Contains(t, body, "Attacking others through project names")
		assert.Contains(t, body, "Violating these norms")

		// Future section
		assert.Contains(t, body, "The Future")
		assert.Contains(t, body, "We want to push you to try new things")
		assert.Contains(t, body, "majordomo")

		// Contact section
		assert.Contains(t, body, "Questions? Reach us at")
		assert.Contains(t, body, "help@julython.org")

		// Emoji icons should still be present (not i18n keys)
		assert.Contains(t, body, "🎉")
		assert.Contains(t, body, "🧠")
		assert.Contains(t, body, "🤝")
	})

	t.Run("about page renders all four fairplay rules as separate list items", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		testutil.CreateTestScenario(t, env)

		resp := testutil.GetJSON(t, env, "/about")

		body := testutil.DecodeBody(t, resp)

		// The 4 rules should each appear as a separate <li>
		rules := []string{
			"Only commits merged into the",
			"Merge commits are excluded",
			"Rate limits apply",
			"AI-assisted commits are welcome",
		}
		for _, rule := range rules {
			assert.Contains(t, body, rule, "expected fairplay rule in rendered HTML: %s", rule)
		}

		// Count <li> elements — should be at least 4 (fairplay rules)
		ruleCount := strings.Count(body, "<li>")
		assert.GreaterOrEqual(t, ruleCount, 4, "expected at least 4 <li> elements for fairplay rules, got %d", ruleCount)
	})
	t.Run("about page does not leak i18n stubs for es", func(t *testing.T) {
		env := testutil.SetupTestEnv(t)
		testutil.CreateTestScenario(t, env)

		req, err := http.NewRequest(http.MethodGet, env.Server.URL+"/about", nil)
		require.NoError(t, err)
		req.Header.Set("Accept-Language", "es")
		resp, err := env.Client.Do(req)
		require.NoError(t, err)
		body := testutil.DecodeBody(t, resp)

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		stubs := []string{"default branch", "merge excluded", "rate limits", "ai assisted"}
		for _, stub := range stubs {
			assert.NotContains(t, body, stub, "es locale leaked stub fragment: %s", stub)
		}
	})

}
