package text_test

import (
	"context"
	"strings"
	"testing"

	"github.com/invopop/ctxi18n"

	templ "github.com/a-h/templ"

	"july/internal/components/text"
	"july/internal/i18n"
)

func localeContext(t *testing.T, code string) context.Context {
	t.Helper()
	if err := i18n.Init(); err != nil {
		t.Fatalf("i18n.Init: %v", err)
	}
	ctx, _ := ctxi18n.WithLocale(context.Background(), code)
	return ctx
}

func renderToString(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	var sb strings.Builder
	if err := c.Render(ctx, &sb); err != nil {
		t.Fatalf("render: %v", err)
	}
	return sb.String()
}

func TestStrong(t *testing.T) {
	ctx := localeContext(t, "en")
	if got := renderToString(t, ctx, text.Strong("help.timingStart")); got != "<strong>Start time</strong>" {
		t.Errorf("Strong without class = %q", got)
	}
	if got := renderToString(t, ctx, text.Strong("help.timingStart", "font-bold")); got != `<strong class="font-bold">Start time</strong>` {
		t.Errorf("Strong with class = %q", got)
	}
	if got := renderToString(t, ctx, text.Strong("help.timingStart", "font-bold", "text-xl")); got != `<strong class="font-bold text-xl">Start time</strong>` {
		t.Errorf("Strong with multiple classes = %q", got)
	}
}

func TestSpan(t *testing.T) {
	ctx := localeContext(t, "en")
	if got := renderToString(t, ctx, text.Span("help.timingStart")); got != "<span>Start time</span>" {
		t.Errorf("Span without class = %q", got)
	}
	if got := renderToString(t, ctx, text.Span("help.timingStart", "text-gray-200")); got != `<span class="text-gray-200">Start time</span>` {
		t.Errorf("Span with class = %q", got)
	}
}

func TestLink(t *testing.T) {
	ctx := localeContext(t, "en")
	if got := renderToString(t, ctx, text.Link("/x", "help.timingStart")); got != `<a href="/x">Start time</a>` {
		t.Errorf("Link without class = %q", got)
	}
	if got := renderToString(t, ctx, text.Link("/x", "help.timingStart", "underline")); got != `<a href="/x" class="underline">Start time</a>` {
		t.Errorf("Link with class = %q", got)
	}
}

func TestTranslationFollowsLocale(t *testing.T) {
	es := localeContext(t, "es")
	if got := renderToString(t, es, text.Strong("help.timingStart")); !strings.Contains(got, "Hora de inicio") {
		t.Errorf("es translation missing: %q", got)
	}
	pt := localeContext(t, "pt")
	if got := renderToString(t, pt, text.Link("/x", "help.timingStart")); !strings.Contains(got, "Hora de início") {
		t.Errorf("pt translation missing: %q", got)
	}
}

func TestContentIsEscaped(t *testing.T) {
	ctx := localeContext(t, "en")
	// help.teamSlugify contains single quotes; templ must escape them
	// rather than render raw markup-affecting characters.
	if got := renderToString(t, ctx, text.Strong("help.teamSlugify")); !strings.Contains(got, "&#39;") {
		t.Errorf("content was not escaped: %q", got)
	}
	if got := renderToString(t, ctx, text.Link("/x?a=1&b=2", "help.timingStart")); !strings.Contains(got, `href="/x?a=1&amp;b=2"`) {
		t.Errorf("href was not escaped: %q", got)
	}
}