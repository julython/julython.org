package shared

import (
	"context"
	"strings"

	c18n "github.com/invopop/ctxi18n/i18n"
	templ "github.com/a-h/templ"
)

// Localized returns a value that can be passed as an argument to i18n.T so that
// a templ.Component gets injected into a translation string's %{key} placeholder.
//
// i18n.T / c18n.M.Replace fills each %{key} with fmt.Sprint(value); localizedHTML
// implements String() so that value is the component rendered to HTML. Rendering
// happens lazily with ctx, which must carry the active locale — otherwise any
// i18n.T() call inside the component returns !(MISSING LOCALE).
//
// The component's markup is emitted as-is. Callers are responsible for escaping
// any user-controlled text inside the component (render it through templ's native
// text nodes, never unsafe HTML).
func Localized(ctx context.Context, placeholder string, component templ.Component) c18n.M {
	return c18n.M{placeholder: localizedHTML{ctx: ctx, component: component}}
}

// LocalizedMap converts a mapping of translation placeholder names to
// templ.Components into a c18n.M for use with i18n.T. Each key must match a
// %{placeholder} in the translation string:
//
//	i18n.T(ctx, "help.scoringFull", shared.LocalizedMap(ctx, map[string]templ.Component{
//		"commits": text.Strong("help.commits"),
//		"metrics": text.Span("help.metrics", "text-gray-300"),
//	}))
//
// Rendering happens lazily with ctx, which must carry the active locale —
// otherwise any i18n.T() call inside a component returns !(MISSING LOCALE).
//
// The components' markup is emitted as-is. Callers are responsible for
// escaping any user-controlled text inside the components (render it through
// templ's native text nodes, never unsafe HTML).
func LocalizedMap(ctx context.Context, components map[string]templ.Component) c18n.M {
	m := make(c18n.M, len(components))
	for name, component := range components {
		m[name] = localizedHTML{ctx: ctx, component: component}
	}
	return m
}

// localizedHTML renders its component to a string when fmt formats it (which is
// exactly what c18n.M.Replace does while substituting %{placeholders}).
type localizedHTML struct {
	ctx     context.Context
	component templ.Component
}

func (h localizedHTML) String() string {
	var sb strings.Builder
	if err := h.component.Render(h.ctx, &sb); err != nil {
		return ""
	}
	return sb.String()
}
