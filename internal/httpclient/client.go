package httpclient

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gsolski/postie/internal/model"
)

const defaultTimeout = 30 * time.Second

// Client sends requests using a reused underlying http.Client.
type Client struct {
	http *http.Client
}

// New returns a Client that does not follow redirects (matching curl's default)
// and applies a sensible timeout.
func New() *Client {
	return &Client{
		http: &http.Client{
			Timeout: defaultTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// Send builds and performs the HTTP request described by req and returns the
// captured response. The provided context governs cancellation and timeout.
func (c *Client) Send(ctx context.Context, req *model.Request) (*model.Response, error) {
	httpReq, err := build(ctx, req)
	if err != nil {
		return nil, err
	}

	start := time.Now()
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}
	elapsed := time.Since(start)

	return &model.Response{
		Status:     resp.Status,
		StatusCode: resp.StatusCode,
		Proto:      resp.Proto,
		Headers:    flattenHeaders(resp.Header),
		Body:       string(body),
		Duration:   elapsed,
		Size:       int64(len(body)),
	}, nil
}

func build(ctx context.Context, req *model.Request) (*http.Request, error) {
	target, err := buildURL(req)
	if err != nil {
		return nil, err
	}

	body, contentType := buildBody(req)

	method := req.Method
	if method == "" {
		method = http.MethodGet
	}

	httpReq, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	for _, h := range req.Headers {
		if h.Enabled {
			httpReq.Header.Add(h.Name, h.Value)
		}
	}
	if contentType != "" && httpReq.Header.Get("Content-Type") == "" {
		httpReq.Header.Set("Content-Type", contentType)
	}

	applyAuth(httpReq, req.Auth)
	return httpReq, nil
}

func buildURL(req *model.Request) (string, error) {
	u, err := url.Parse(req.URL)
	if err != nil {
		return "", fmt.Errorf("parse url: %w", err)
	}
	q := u.Query()
	for _, p := range req.Params {
		if p.Enabled {
			q.Add(p.Name, p.Value)
		}
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func buildBody(req *model.Request) (io.Reader, string) {
	switch req.Body.Type {
	case model.BodyJSON:
		return strings.NewReader(req.Body.Raw), "application/json"
	case model.BodyRaw:
		return strings.NewReader(req.Body.Raw), ""
	case model.BodyForm:
		values := url.Values{}
		for _, kv := range req.Body.Form {
			if kv.Enabled {
				values.Add(kv.Name, kv.Value)
			}
		}
		return strings.NewReader(values.Encode()), "application/x-www-form-urlencoded"
	default:
		return nil, ""
	}
}

func applyAuth(httpReq *http.Request, auth model.Auth) {
	switch auth.Type {
	case model.AuthBearer:
		httpReq.Header.Set("Authorization", "Bearer "+auth.Token)
	case model.AuthBasic:
		httpReq.SetBasicAuth(auth.Username, auth.Password)
	case model.AuthAPIKey:
		if auth.KeyIn == model.APIKeyQuery {
			q := httpReq.URL.Query()
			q.Set(auth.KeyName, auth.KeyValue)
			httpReq.URL.RawQuery = q.Encode()
		} else {
			httpReq.Header.Set(auth.KeyName, auth.KeyValue)
		}
	}
}

func flattenHeaders(h http.Header) []model.KeyValue {
	out := make([]model.KeyValue, 0, len(h))
	for name, values := range h {
		out = append(out, model.KeyValue{
			Name:    name,
			Value:   strings.Join(values, ", "),
			Enabled: true,
		})
	}
	return out
}
