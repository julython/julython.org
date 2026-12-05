package i18n

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/invopop/ctxi18n"
	c18n "github.com/invopop/ctxi18n/i18n"

	"july/internal/shared"

	templ "github.com/a-h/templ"
)

// inlineAnchor renders a safe inline link. Its attributes and label are authored
// in this test (no untrusted input reaches the output), mirroring how the help
// page injects a styled <a> through shared.Localized.
func inlineAnchor(href, label string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := fmt.Fprintf(w, `<a href="%s">%s</a>`, href, label)
		return err
	})
}

// TestLocalizedInjection verifies that a templ.Component injected via shared.Localized
// renders as real HTML inside a %{link} placeholder, that the surrounding sentence
// comes from the stored translation, and that all three supported locales render.
func TestLocalizedInjection(t *testing.T) {
	if err := Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}

	withLocale := func(code string) context.Context {
		ctx, _ := ctxi18n.WithLocale(context.Background(), code)
		return ctx
	}

	blogLink := func(ctx context.Context) string {
		return c18n.T(ctx, "help.blogLink", shared.Localized(ctx, "link", inlineAnchor("/blog/scoring-2026", "blog")))
	}
	pyConLink := func(ctx context.Context) string {
		return c18n.T(ctx, "help.pyConLink", shared.Localized(ctx, "link", inlineAnchor("https://policies.python.org/us.pycon.org/code-of-conduct/", "PyCon")))
	}

	en := withLocale("en")
	es := withLocale("es")
	pt := withLocale("pt")

	t.Run("en injected anchor renders as raw HTML", func(t *testing.T) {
		out := blogLink(en)
		if !strings.Contains(out, `<a href="/blog/scoring-2026">blog</a>`) {
			t.Errorf("anchor not injected raw: %q", out)
		}
		if !strings.Contains(out, "See our detailed guide on the") {
			t.Errorf("sentence not present: %q", out)
		}
	})

	t.Run("en pyCon anchor renders as raw HTML", func(t *testing.T) {
		out := pyConLink(en)
		if !strings.Contains(out, `https://policies.python.org/us.pycon.org/code-of-conduct`) {
			t.Errorf("pyCon anchor not injected: %q", out)
		}
		if !strings.Contains(out, "Julython uses roughly the same code of conduct policy as") {
			t.Errorf("pyCon sentence missing: %q", out)
		}
	})

	t.Run("en anchor is never HTML-escaped", func(t *testing.T) {
		if strings.Contains(blogLink(en), "&lt;a href=") {
			t.Errorf("anchor was escaped: %q", blogLink(en))
		}
	})

	t.Run("es uses the translated sentence but keeps the injected anchor", func(t *testing.T) {
		out := blogLink(es)
		if !strings.Contains(out, `<a href="/blog/scoring-2026">blog</a>`) {
			t.Errorf("es anchor not injected: %q", out)
		}
		if !strings.Contains(out, "Consulta nuestra guía detallada sobre") {
			t.Errorf("es sentence missing: %q", out)
		}
	})

	t.Run("pt uses the translated sentence but keeps the injected anchor", func(t *testing.T) {
		out := blogLink(pt)
		if !strings.Contains(out, `<a href="/blog/scoring-2026">blog</a>`) {
			t.Errorf("pt anchor not injected: %q", out)
		}
		if !strings.Contains(out, "Consulte nossa guia detalhada sobre") {
			t.Errorf("pt sentence missing: %q", out)
		}
	})
}
