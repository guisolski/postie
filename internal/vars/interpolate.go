package vars

import (
	"maps"
	"regexp"
	"strings"

	"github.com/gsolski/postie/internal/model"
)

const tmplPattern = `\{\{\s*([\w.-]+)\s*\}\}`

// Scope is a resolved, flattened variable lookup. Build it with NewScope so the
// environment correctly overrides collection variables.
type Scope struct {
	vars map[string]string
	re   *regexp.Regexp
}

// NewScope merges collection variables with an environment, with the
// environment taking precedence. Either argument may be nil.
func NewScope(collection map[string]string, env *model.Environment) Scope {
	merged := make(map[string]string, len(collection))
	maps.Copy(merged, collection)
	if env != nil {
		maps.Copy(merged, env.Vars)
	}
	return Scope{vars: merged, re: regexp.MustCompile(tmplPattern)}
}

// Expand replaces every {{name}} occurrence with its value. Unknown variables
// are left untouched so the user can see what failed to resolve.
func (s Scope) Expand(in string) string {
	if in == "" || !strings.Contains(in, "{{") {
		return in
	}
	return s.re.ReplaceAllStringFunc(in, func(match string) string {
		name := s.re.FindStringSubmatch(match)[1]
		if v, ok := s.vars[name]; ok {
			return v
		}
		return match
	})
}

// ExpandKeyValues returns a copy of the enabled pairs with names and values
// expanded. Disabled pairs are dropped.
func (s Scope) ExpandKeyValues(in []model.KeyValue) []model.KeyValue {
	out := make([]model.KeyValue, 0, len(in))
	for _, kv := range in {
		if !kv.Enabled {
			continue
		}
		out = append(out, model.KeyValue{
			Name:    s.Expand(kv.Name),
			Value:   s.Expand(kv.Value),
			Enabled: true,
		})
	}
	return out
}

// Names returns the variable names referenced by the input, useful for
// highlighting unresolved templates.
func Names(in string) []string {
	matches := regexp.MustCompile(tmplPattern).FindAllStringSubmatch(in, -1)
	names := make([]string, 0, len(matches))
	for _, m := range matches {
		names = append(names, m[1])
	}
	return names
}
