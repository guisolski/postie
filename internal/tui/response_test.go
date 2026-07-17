package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/gsolski/postie/internal/model"
)

func jsonResponse() *model.Response {
	return &model.Response{
		Status:     "200 OK",
		StatusCode: 200,
		Headers:    []model.KeyValue{{Name: "Content-Type", Value: "application/json", Enabled: true}},
		Body:       `{"user":{"name":"ada","tags":[1,2,3]}}`,
		Size:       38,
	}
}

func keyRunes(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestViewerBuiltForJSON(t *testing.T) {
	rv := resizeResp(newRespView(newStyles()), 80, 30)
	rv = setResponse(rv, jsonResponse())
	if rv.viewer == nil {
		t.Fatal("viewer not constructed for JSON response")
	}
	view := rv.view(true)
	if !strings.Contains(view, "TREE") {
		t.Fatalf("peep status bar missing from view:\n%s", view)
	}
	if !strings.Contains(view, "user") {
		t.Fatalf("root key not rendered:\n%s", view)
	}
	if got, want := lipgloss.Height(rv.viewer.View()), rv.vp.Height; got != want {
		t.Fatalf("viewer height %d, want viewport height %d", got, want)
	}
}

func TestViewerSniffsUnlabeledJSON(t *testing.T) {
	r := jsonResponse()
	r.Headers = []model.KeyValue{{Name: "Content-Type", Value: "text/plain", Enabled: true}}
	rv := resizeResp(newRespView(newStyles()), 80, 30)
	rv = setResponse(rv, r)
	if rv.viewer == nil {
		t.Fatal("viewer not constructed for sniffed JSON body")
	}
}

func TestPlainViewportForNonJSON(t *testing.T) {
	r := jsonResponse()
	r.Headers = nil
	r.Body = "<html><body>hi</body></html>"
	rv := resizeResp(newRespView(newStyles()), 80, 30)
	rv = setResponse(rv, r)
	if rv.viewer != nil {
		t.Fatal("viewer should be nil for non-JSON body")
	}
	if !strings.Contains(rv.view(true), "<html>") {
		t.Fatal("plain body not rendered in viewport")
	}
}

func TestHeadersTabToggle(t *testing.T) {
	rv := resizeResp(newRespView(newStyles()), 80, 30)
	rv = setResponse(rv, jsonResponse())
	rv, _ = updateResp(rv, keyRunes("t"))
	if rv.tab != tabRespHeaders {
		t.Fatal("t did not switch to headers tab")
	}
	if !strings.Contains(rv.view(true), "Content-Type") {
		t.Fatal("headers tab does not render header names")
	}
	rv, _ = updateResp(rv, keyRunes("t"))
	if rv.tab != tabRespBody {
		t.Fatal("t did not switch back to body tab")
	}
}

func TestEmbeddedViewerIgnoresQuit(t *testing.T) {
	rv := resizeResp(newRespView(newStyles()), 80, 30)
	rv = setResponse(rv, jsonResponse())
	_, cmd := updateResp(rv, keyRunes("q"))
	if cmd != nil {
		t.Fatal("q inside embedded viewer must not emit a command (quit)")
	}
}

func TestSearchInputCapturesKeys(t *testing.T) {
	rv := resizeResp(newRespView(newStyles()), 80, 30)
	rv = setResponse(rv, jsonResponse())
	rv, _ = updateResp(rv, keyRunes("/"))
	if !rv.inputActive() {
		t.Fatal("search input not active after /")
	}
	rv, _ = updateResp(rv, keyRunes("t"))
	if rv.tab != tabRespBody {
		t.Fatal("t while typing in search must not toggle tabs")
	}
	rv, _ = updateResp(rv, tea.KeyMsg{Type: tea.KeyEsc})
	if rv.inputActive() {
		t.Fatal("esc did not leave search input")
	}
}
