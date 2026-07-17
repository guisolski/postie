package curl

import (
	"testing"

	"github.com/gsolski/postie/internal/model"
)

func headerValue(r *model.Request, name string) (string, bool) {
	for _, h := range r.Headers {
		if h.Name == name {
			return h.Value, true
		}
	}
	return "", false
}

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		wantErr bool
		check   func(t *testing.T, r *model.Request)
	}{
		{
			name: "simple get",
			in:   "curl https://api.example.com/users",
			check: func(t *testing.T, r *model.Request) {
				if r.Method != "GET" {
					t.Errorf("method = %q, want GET", r.Method)
				}
				if r.URL != "https://api.example.com/users" {
					t.Errorf("url = %q", r.URL)
				}
			},
		},
		{
			name: "explicit method and header",
			in:   `curl -X DELETE https://api.example.com/users/1 -H "Accept: application/json"`,
			check: func(t *testing.T, r *model.Request) {
				if r.Method != "DELETE" {
					t.Errorf("method = %q, want DELETE", r.Method)
				}
				if v, ok := headerValue(r, "Accept"); !ok || v != "application/json" {
					t.Errorf("Accept header = %q ok=%v", v, ok)
				}
			},
		},
		{
			name: "data implies post and json body",
			in:   `curl https://api.example.com/users -H 'Content-Type: application/json' -d '{"name":"ada"}'`,
			check: func(t *testing.T, r *model.Request) {
				if r.Method != "POST" {
					t.Errorf("method = %q, want POST", r.Method)
				}
				if r.Body.Type != model.BodyJSON {
					t.Errorf("body type = %q, want json", r.Body.Type)
				}
				if r.Body.Raw != `{"name":"ada"}` {
					t.Errorf("body = %q", r.Body.Raw)
				}
			},
		},
		{
			name: "form body detected",
			in:   `curl -d 'a=1&b=2' https://api.example.com/form`,
			check: func(t *testing.T, r *model.Request) {
				if r.Body.Type != model.BodyForm {
					t.Fatalf("body type = %q, want form", r.Body.Type)
				}
				if len(r.Body.Form) != 2 || r.Body.Form[0].Name != "a" || r.Body.Form[1].Value != "2" {
					t.Errorf("form = %+v", r.Body.Form)
				}
			},
		},
		{
			name: "basic auth via -u",
			in:   `curl -u admin:secret https://api.example.com/`,
			check: func(t *testing.T, r *model.Request) {
				if r.Auth.Type != model.AuthBasic || r.Auth.Username != "admin" || r.Auth.Password != "secret" {
					t.Errorf("auth = %+v", r.Auth)
				}
			},
		},
		{
			name: "bearer promoted from header",
			in:   `curl https://api.example.com/ -H 'Authorization: Bearer abc123'`,
			check: func(t *testing.T, r *model.Request) {
				if r.Auth.Type != model.AuthBearer || r.Auth.Token != "abc123" {
					t.Errorf("auth = %+v", r.Auth)
				}
				if _, ok := headerValue(r, "Authorization"); ok {
					t.Errorf("Authorization header should be removed after promotion")
				}
			},
		},
		{
			name: "multiline continuation and --flag=value",
			in:   "curl --request POST \\\n  --url https://api.example.com/x \\\n  --header 'X-Trace: 1'",
			check: func(t *testing.T, r *model.Request) {
				if r.Method != "POST" {
					t.Errorf("method = %q", r.Method)
				}
				if r.URL != "https://api.example.com/x" {
					t.Errorf("url = %q", r.URL)
				}
				if v, _ := headerValue(r, "X-Trace"); v != "1" {
					t.Errorf("X-Trace = %q", v)
				}
			},
		},
		{
			name: "get flag keeps method get with data",
			in:   `curl -G -d 'q=search' https://api.example.com/find`,
			check: func(t *testing.T, r *model.Request) {
				if r.Method != "GET" {
					t.Errorf("method = %q, want GET", r.Method)
				}
			},
		},
		{
			name: "boolean flags ignored",
			in:   `curl -L -k --compressed https://api.example.com/`,
			check: func(t *testing.T, r *model.Request) {
				if r.URL != "https://api.example.com/" {
					t.Errorf("url = %q", r.URL)
				}
			},
		},
		{
			name:    "no url errors",
			in:      `curl -X GET -H 'Accept: */*'`,
			wantErr: true,
		},
		{
			name:    "empty errors",
			in:      ``,
			wantErr: true,
		},
		{
			name: "preserves template variables",
			in:   `curl '{{base_url}}/users' -H 'Authorization: Bearer {{token}}'`,
			check: func(t *testing.T, r *model.Request) {
				if r.URL != "{{base_url}}/users" {
					t.Errorf("url = %q", r.URL)
				}
				if r.Auth.Token != "{{token}}" {
					t.Errorf("token = %q", r.Auth.Token)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := Parse(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			tt.check(t, r)
		})
	}
}
