package i18n

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// TestLocaleValuesAvoidJSONEscapables guards against a ctxi18n v0.9.0 bug:
// Dict.UnmarshalJSON takes string values as raw JSON bytes without decoding
// them, so characters that encoding/json escapes while invopop/yaml converts
// the locale YAML to JSON ('<', '>', '&', '"', '\', and control characters
// such as newlines) survive as literal escape sequences in rendered
// translations — a heading value containing "&" once rendered as
// "Project analysis \u0026 AI reviews". Reword any value containing these
// characters instead of using them.
func TestLocaleValuesAvoidJSONEscapables(t *testing.T) {
	bad := []rune{'<', '>', '&', '"', '\\', '\n', '\r', '\t'}
	entries, err := localeFS.ReadDir("locales")
	if err != nil {
		t.Fatalf("reading locales dir: %v", err)
	}
	checked := 0
	for _, e := range entries {
		if e.IsDir() || (!strings.HasSuffix(e.Name(), ".yaml") && !strings.HasSuffix(e.Name(), ".yml")) {
			continue
		}
		data, err := localeFS.ReadFile("locales/" + e.Name())
		if err != nil {
			t.Fatalf("reading %s: %v", e.Name(), err)
		}
		var root map[string]any
		if err := yaml.Unmarshal(data, &root); err != nil {
			t.Fatalf("parsing %s: %v", e.Name(), err)
		}
		checkNodeForEscapables(t, e.Name(), root, bad)
		checked++
	}
	if checked == 0 {
		t.Fatal("no locale files checked")
	}
}

func checkNodeForEscapables(t *testing.T, file string, node any, bad []rune) {
	t.Helper()
	switch v := node.(type) {
	case string:
		for _, r := range bad {
			if strings.ContainsRune(v, r) {
				t.Errorf("%s: value %q contains %q, which ctxi18n v0.9.0 renders as a literal JSON escape; reword it", file, v, string(r))
			}
		}
	case map[string]any:
		for _, child := range v {
			checkNodeForEscapables(t, file, child, bad)
		}
	case []any:
		for _, child := range v {
			checkNodeForEscapables(t, file, child, bad)
		}
	}
}