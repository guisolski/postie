package vars

import (
	"testing"

	"github.com/gsolski/postie/internal/model"
)

func TestExpand(t *testing.T) {
	collection := map[string]string{"base": "https://col.example.com", "token": "col-token"}
	env := &model.Environment{Name: "dev", Vars: map[string]string{"token": "env-token"}}
	s := NewScope(collection, env)

	tests := []struct {
		in   string
		want string
	}{
		{"{{base}}/users", "https://col.example.com/users"},
		{"Bearer {{token}}", "Bearer env-token"},      // env overrides collection
		{"{{ base }}/x", "https://col.example.com/x"}, // whitespace tolerated
		{"{{missing}}", "{{missing}}"},                // unknown left intact
		{"no templates here", "no templates here"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := s.Expand(tt.in); got != tt.want {
			t.Errorf("Expand(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestExpandKeyValuesDropsDisabled(t *testing.T) {
	s := NewScope(map[string]string{"v": "1"}, nil)
	in := []model.KeyValue{
		{Name: "a", Value: "{{v}}", Enabled: true},
		{Name: "b", Value: "2", Enabled: false},
	}
	out := s.ExpandKeyValues(in)
	if len(out) != 1 {
		t.Fatalf("len = %d, want 1", len(out))
	}
	if out[0].Value != "1" {
		t.Errorf("value = %q, want 1", out[0].Value)
	}
}

func TestNilEnv(t *testing.T) {
	s := NewScope(map[string]string{"x": "y"}, nil)
	if got := s.Expand("{{x}}"); got != "y" {
		t.Errorf("got %q", got)
	}
}
