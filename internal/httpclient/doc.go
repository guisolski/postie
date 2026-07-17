// Package httpclient sends a model.Request over HTTP and captures timing, size
// and the full response. It reuses a single http.Client and applies auth
// helpers. Callers are expected to expand {{var}} templates before sending.
package httpclient
