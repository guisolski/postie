package tui

import (
	"fmt"
	"strings"

	"github.com/gsolski/postie/internal/model"
)

func kvToLines(pairs []model.KeyValue, sep string) string {
	var b strings.Builder
	for _, kv := range pairs {
		prefix := ""
		if !kv.Enabled {
			prefix = "# "
		}
		fmt.Fprintf(&b, "%s%s%s%s\n", prefix, kv.Name, sep, kv.Value)
	}
	return strings.TrimRight(b.String(), "\n")
}

func linesToKV(text, sep string) []model.KeyValue {
	var out []model.KeyValue
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		enabled := true
		if rest, ok := strings.CutPrefix(line, "#"); ok {
			enabled = false
			line = strings.TrimSpace(rest)
		}
		name, value, ok := strings.Cut(line, sep)
		if !ok {
			continue
		}
		out = append(out, model.KeyValue{
			Name:    strings.TrimSpace(name),
			Value:   strings.TrimSpace(value),
			Enabled: enabled,
		})
	}
	return out
}

func bodyToText(b model.Body) string {
	if b.Type == model.BodyForm {
		return kvToLines(b.Form, "=")
	}
	return b.Raw
}

func textToBody(t model.BodyType, text string) model.Body {
	switch t {
	case model.BodyForm:
		return model.Body{Type: t, Form: linesToKV(text, "=")}
	case model.BodyNone:
		return model.Body{Type: model.BodyNone}
	default:
		return model.Body{Type: t, Raw: text}
	}
}

func authToText(a model.Auth) string {
	switch a.Type {
	case model.AuthBearer:
		return "token: " + a.Token
	case model.AuthBasic:
		return fmt.Sprintf("username: %s\npassword: %s", a.Username, a.Password)
	case model.AuthAPIKey:
		in := a.KeyIn
		if in == "" {
			in = model.APIKeyHeader
		}
		return fmt.Sprintf("name: %s\nvalue: %s\nin: %s", a.KeyName, a.KeyValue, in)
	default:
		return ""
	}
}

func authTemplate(t model.AuthType) string {
	switch t {
	case model.AuthBearer:
		return "token: "
	case model.AuthBasic:
		return "username: \npassword: "
	case model.AuthAPIKey:
		return "name: \nvalue: \nin: header"
	default:
		return ""
	}
}

func textToAuth(t model.AuthType, text string) model.Auth {
	fields := parseFields(text)
	switch t {
	case model.AuthBearer:
		return model.Auth{Type: t, Token: fields["token"]}
	case model.AuthBasic:
		return model.Auth{Type: t, Username: fields["username"], Password: fields["password"]}
	case model.AuthAPIKey:
		in := model.APIKeyLocation(fields["in"])
		if in != model.APIKeyQuery {
			in = model.APIKeyHeader
		}
		return model.Auth{Type: t, KeyName: fields["name"], KeyValue: fields["value"], KeyIn: in}
	default:
		return model.Auth{Type: model.AuthNone}
	}
}

func parseFields(text string) map[string]string {
	fields := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		name, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields[strings.ToLower(strings.TrimSpace(name))] = strings.TrimSpace(value)
	}
	return fields
}
