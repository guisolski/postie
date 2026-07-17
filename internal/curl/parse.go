package curl

import (
	"fmt"
	"strings"

	"github.com/google/shlex"

	"github.com/gsolski/postie/internal/model"
)

// Parse converts a curl command string into a Request. Line continuations
// (trailing backslashes) are supported, as are most common flags:
//
//	-X/--request, -H/--header, -d/--data/--data-raw/--data-binary,
//	-u/--user, -G/--get, --url, -b/--cookie, and a bare URL argument.
func Parse(input string) (*model.Request, error) {
	input = stripContinuations(input)
	tokens, err := shlex.Split(input)
	if err != nil {
		return nil, fmt.Errorf("tokenize curl: %w", err)
	}
	if len(tokens) == 0 {
		return nil, fmt.Errorf("empty curl command")
	}
	if strings.EqualFold(tokens[0], "curl") {
		tokens = tokens[1:]
	}

	req := model.NewRequest()
	req.Body = model.Body{Type: model.BodyNone}

	var (
		dataParts []string
		explicitX bool
		useGet    bool
	)

	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		flag, inlineVal, hasInline := splitInline(tok)

		next := func() (string, bool) {
			if hasInline {
				return inlineVal, true
			}
			if i+1 < len(tokens) {
				i++
				return tokens[i], true
			}
			return "", false
		}

		switch {
		case flag == "-X" || flag == "--request":
			if v, ok := next(); ok {
				req.Method = strings.ToUpper(v)
				explicitX = true
			}
		case flag == "-H" || flag == "--header":
			if v, ok := next(); ok {
				addHeader(req, v)
			}
		case flag == "-d" || flag == "--data" || flag == "--data-raw" ||
			flag == "--data-ascii" || flag == "--data-binary" || flag == "--data-urlencode":
			if v, ok := next(); ok {
				dataParts = append(dataParts, v)
			}
		case flag == "-u" || flag == "--user":
			if v, ok := next(); ok {
				user, pass, _ := strings.Cut(v, ":")
				req.Auth = model.Auth{Type: model.AuthBasic, Username: user, Password: pass}
			}
		case flag == "-b" || flag == "--cookie":
			if v, ok := next(); ok {
				addHeader(req, "Cookie: "+v)
			}
		case flag == "-G" || flag == "--get":
			useGet = true
		case flag == "--url":
			if v, ok := next(); ok {
				req.URL = v
			}
		case flag == "-A" || flag == "--user-agent":
			if v, ok := next(); ok {
				addHeader(req, "User-Agent: "+v)
			}
		case flag == "-e" || flag == "--referer":
			if v, ok := next(); ok {
				addHeader(req, "Referer: "+v)
			}
		case strings.HasPrefix(flag, "-") && flag != "-":
			continue
		default:
			if req.URL == "" {
				req.URL = tok
			}
		}
	}

	if len(dataParts) > 0 {
		applyBody(req, strings.Join(dataParts, "&"))
		if !explicitX && !useGet {
			req.Method = "POST"
		}
	}
	if useGet {
		req.Method = "GET"
	}
	if req.URL == "" {
		return nil, fmt.Errorf("no URL found in curl command")
	}
	deriveAuthFromHeaders(req)
	return req, nil
}

func stripContinuations(s string) string {
	s = strings.ReplaceAll(s, "\\\r\n", " ")
	s = strings.ReplaceAll(s, "\\\n", " ")
	return s
}

func splitInline(tok string) (flag, val string, hasInline bool) {
	if !strings.HasPrefix(tok, "--") {
		return tok, "", false
	}
	if name, v, ok := strings.Cut(tok, "="); ok {
		return name, v, true
	}
	return tok, "", false
}

func addHeader(req *model.Request, raw string) {
	name, value, ok := strings.Cut(raw, ":")
	if !ok {
		return
	}
	req.Headers = append(req.Headers, model.KeyValue{
		Name:    strings.TrimSpace(name),
		Value:   strings.TrimSpace(value),
		Enabled: true,
	})
}

func applyBody(req *model.Request, data string) {
	ct := contentType(req)
	switch {
	case strings.Contains(ct, "application/x-www-form-urlencoded") ||
		(ct == "" && looksLikeForm(data)):
		req.Body = model.Body{Type: model.BodyForm, Form: parseForm(data)}
	case strings.Contains(ct, "application/json") || looksLikeJSON(data):
		req.Body = model.Body{Type: model.BodyJSON, Raw: data}
	default:
		req.Body = model.Body{Type: model.BodyRaw, Raw: data}
	}
}

func contentType(req *model.Request) string {
	for _, h := range req.Headers {
		if strings.EqualFold(h.Name, "Content-Type") {
			return strings.ToLower(h.Value)
		}
	}
	return ""
}

func looksLikeJSON(s string) bool {
	s = strings.TrimSpace(s)
	return strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[")
}

func looksLikeForm(s string) bool {
	if looksLikeJSON(s) {
		return false
	}
	return strings.Contains(s, "=")
}

func parseForm(data string) []model.KeyValue {
	var out []model.KeyValue
	for _, pair := range strings.Split(data, "&") {
		if pair == "" {
			continue
		}
		k, v, _ := strings.Cut(pair, "=")
		out = append(out, model.KeyValue{Name: k, Value: v, Enabled: true})
	}
	return out
}

func deriveAuthFromHeaders(req *model.Request) {
	if req.Auth.Type != model.AuthNone {
		return
	}
	for i, h := range req.Headers {
		if !strings.EqualFold(h.Name, "Authorization") {
			continue
		}
		if after, ok := cutPrefixFold(h.Value, "Bearer "); ok {
			req.Auth = model.Auth{Type: model.AuthBearer, Token: strings.TrimSpace(after)}
			req.Headers = append(req.Headers[:i], req.Headers[i+1:]...)
			return
		}
	}
}

func cutPrefixFold(s, prefix string) (string, bool) {
	if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
		return s[len(prefix):], true
	}
	return s, false
}
