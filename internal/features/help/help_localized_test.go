package help_test

import (
	"net/http"
	"testing"

	"july/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// bodyForHelp fetches /help, optionally switching language via Accept-Language.
func bodyForHelp(t *testing.T, env *testutil.TestEnv, lang string) string {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, env.Server.URL+"/help", nil)
	require.NoError(t, err)
	if lang != "" {
		req.Header.Set("Accept-Language", lang)
	}
	resp, err := env.Client.Do(req)
	require.NoError(t, err)
	return testutil.DecodeBody(t, resp)
}

// TestHelpInlineComponentInjection verifies that templ.components injected via
// shared.Localized render as real HTML inside a %{link} placeholder, and that
// the surrounding sentence is translated per locale.
func TestHelpInlineComponentInjection(t *testing.T) {
	env := testutil.SetupTestEnv(t)
	testutil.CreateTestScenario(t, env)

	t.Run("english renders the injected anchor as raw HTML", func(t *testing.T) {
		body := bodyForHelp(t, env, "")

		// The blog link was injected as a templ.Component into %{link}; it must
		// surface as real HTML (never escaped to &lt;a), and the sentence around
		// it comes from the stored translation value.
		assert.Contains(t, body, `href="/blog/scoring-2026"`)
		assert.Contains(t, body, `>blog</a>`)
		assert.Contains(t, body, "See our detailed guide on the")

		// Code of conduct anchor injected the same way.
		assert.Contains(t, body, `policies.python.org/us.pycon.org/code-of-conduct`)
		assert.Contains(t, body, "Julython uses roughly the same code of conduct policy as")
	})

	t.Run("english does not HTML-escape the injected anchor", func(t *testing.T) {
		body := bodyForHelp(t, env, "")
		// If injection failed, templ would render the markup as escaped text.
		assert.NotContains(t, body, "&lt;a href=\"/blog/scoring-2026\"")
	})

	t.Run("spanish uses the translated sentence but keeps the injected anchor", func(t *testing.T) {
		body := bodyForHelp(t, env, "es")
		assert.Contains(t, body, "Consulta nuestra guía detallada sobre")
		assert.Contains(t, body, `href="/blog/scoring-2026"`)
		assert.Contains(t, body, "Julython aplica aproximadamente la misma política de conducta")
	})

	t.Run("portuguese uses the translated sentence but keeps the injected anchor", func(t *testing.T) {
		body := bodyForHelp(t, env, "pt")
		assert.Contains(t, body, "Consulte nossa guia detalhada sobre")
		assert.Contains(t, body, `policies.python.org/us.pycon.org/code-of-conduct`)
		assert.Contains(t, body, "A Julython utiliza aproximadamente a mesma política de conduta de")
	})

	t.Run("multi-placeholder injection renders unescaped in english", func(t *testing.T) {
		body := bodyForHelp(t, env, "")

		// webhookIntro injects two components (link + button) into one sentence;
		// both must surface as real HTML, not escaped tag text.
		assert.Contains(t, body, `href="/profile/webhooks"`)
		assert.NotContains(t, body, `&lt;a href="/profile/webhooks"`)
		assert.Contains(t, body, "find the repository you want to track")

		// No key on the page may render as a missing-translation marker.
		assert.NotContains(t, body, "!(MISSING:")
		assert.Contains(t, body, ">Event</th>")
	})

	t.Run("spanish renders multi-placeholder injection unescaped", func(t *testing.T) {
		body := bodyForHelp(t, env, "es")
		assert.Contains(t, body, `href="/profile/webhooks"`)
		assert.NotContains(t, body, `&lt;a href="/profile/webhooks"`)
		assert.Contains(t, body, ">Evento</th>")
		assert.NotContains(t, body, "!(MISSING:")
	})
}
