package tui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	peepmodel "github.com/guisolski/peep/model"

	"github.com/gsolski/postie/internal/model"
)

type (
	respTab int

	respView struct {
		st           styles
		vp           viewport.Model
		viewer       *peepmodel.App
		tab          respTab
		resp         *model.Response
		err          error
		sending      bool
		spinnerFrame string
		width        int
		height       int
	}
)

const (
	tabRespBody respTab = iota
	tabRespHeaders
)

func newRespView(st styles) respView {
	return respView{st: st, vp: viewport.New(0, 0)}
}

func resizeResp(rv respView, w, h int) respView {
	rv.width = w
	rv.height = h
	rv.vp.Width = w - 2
	rv.vp.Height = h - 4
	if rv.viewer != nil {
		rv.viewer.Update(viewerSizeMsg(rv))
	}
	return refreshResp(rv)
}

func setResponse(rv respView, r *model.Response) respView {
	rv.resp = r
	rv.err = nil
	rv.sending = false
	rv.tab = tabRespBody
	rv.viewer = newViewer(rv, r)
	return refreshResp(rv)
}

// newViewer builds an embedded peep explorer for JSON bodies. It returns nil
// when the body is not JSON (or fails to parse) so callers fall back to the
// plain viewport.
func newViewer(rv respView, r *model.Response) *peepmodel.App {
	if !isJSONBody(r) {
		return nil
	}
	v, err := peepmodel.NewApp([]byte(r.Body), "body", rv.vp.Width, rv.vp.Height)
	if err != nil {
		return nil
	}
	v.SetEmbedded(true)
	v.Update(viewerSizeMsg(rv))
	return v
}

// viewerSizeMsg sizes the embedded viewer to the same box the viewport uses,
// so peep renders exactly the pane's content area.
func viewerSizeMsg(rv respView) tea.WindowSizeMsg {
	return tea.WindowSizeMsg{Width: rv.vp.Width, Height: rv.vp.Height}
}

func setError(rv respView, err error) respView {
	rv.err = err
	rv.resp = nil
	rv.viewer = nil
	rv.sending = false
	return refreshResp(rv)
}

func setSpinner(rv respView, frame string) respView {
	rv.spinnerFrame = frame
	return refreshResp(rv)
}

// viewerActive reports whether the embedded JSON viewer owns the pane's
// content area (and therefore its keystrokes).
func (rv respView) viewerActive() bool {
	return rv.viewer != nil && rv.tab == tabRespBody &&
		rv.resp != nil && rv.err == nil && !rv.sending
}

// inputActive reports whether the viewer's search or filter input is focused,
// so global printable-key bindings can stay typeable.
func (rv respView) inputActive() bool {
	return rv.viewerActive() && rv.viewer.InputActive()
}

func updateResp(rv respView, msg tea.Msg) (respView, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok && km.String() == "t" && rv.resp != nil && !rv.inputActive() {
		if rv.tab == tabRespBody {
			rv.tab = tabRespHeaders
		} else {
			rv.tab = tabRespBody
		}
		return refreshResp(rv), nil
	}
	if rv.viewerActive() {
		mdl, cmd := rv.viewer.Update(msg)
		if v, ok := mdl.(*peepmodel.App); ok {
			rv.viewer = v
		}
		return rv, cmd
	}
	var cmd tea.Cmd
	rv.vp, cmd = rv.vp.Update(msg)
	return rv, cmd
}

func refreshResp(rv respView) respView {
	switch {
	case rv.sending:
		rv.vp.SetContent(rv.st.dim.Render(strings.TrimSpace(rv.spinnerFrame + " sending…")))
	case rv.err != nil:
		rv.vp.SetContent(rv.st.statusErr.Render("Error: " + rv.err.Error()))
	case rv.resp == nil:
		rv.vp.SetContent(rv.st.dim.Render("No response yet · ctrl+r to send"))
	case rv.tab == tabRespHeaders:
		rv.vp.SetContent(renderHeaders(rv.resp, rv.st))
	case rv.viewer == nil:
		rv.vp.SetContent(renderBody(rv.resp))
	}
	return rv
}

func (rv respView) view(focused bool) string {
	pane := rv.st.paneBlurred
	if focused {
		pane = rv.st.paneFocused
	}
	body := rv.vp.View()
	if rv.viewerActive() {
		body = rv.viewer.View()
	}
	content := lipgloss.JoinVertical(lipgloss.Left, rv.statusLine(focused), body)
	return pane.Width(rv.width).Height(rv.height).Render(content)
}

func (rv respView) statusLine(focused bool) string {
	var left string
	if rv.resp == nil {
		left = rv.st.title.Render("Response")
	} else {
		color := rv.st.statusOK
		switch {
		case rv.resp.StatusCode >= 400 || rv.resp.StatusCode == 0:
			color = rv.st.statusErr
		case rv.resp.StatusCode >= 300:
			color = rv.st.statusWarn
		}
		left = fmt.Sprintf("%s  %s  %s",
			color.Render(rv.resp.Status),
			rv.st.dim.Render(rv.resp.Duration.Round(1e6).String()),
			rv.st.dim.Render(humanSize(rv.resp.Size)),
		)
	}

	right := rv.rightStatus(focused)
	if right == "" {
		return left
	}
	gap := max(rv.width-2-lipgloss.Width(left)-lipgloss.Width(right), 1)
	return left + strings.Repeat(" ", gap) + right
}

func (rv respView) rightStatus(focused bool) string {
	parts := make([]string, 0, 2)
	if focused && rv.resp != nil {
		parts = append(parts, rv.tabIndicator())
	}
	if !rv.viewerActive() {
		if scroll := rv.scrollIndicator(); scroll != "" {
			parts = append(parts, scroll)
		}
	}
	return strings.Join(parts, "  ")
}

func (rv respView) tabIndicator() string {
	body := rv.st.tabInactive.Render("Body")
	headers := rv.st.tabInactive.Render("Headers")
	if rv.tab == tabRespHeaders {
		headers = rv.st.tabActive.Render("Headers")
	} else {
		body = rv.st.tabActive.Render("Body")
	}
	return rv.st.dim.Render("t") + " " + body + headers
}

func (rv respView) scrollIndicator() string {
	if rv.vp.TotalLineCount() <= rv.vp.Height {
		return ""
	}
	pct := int(rv.vp.ScrollPercent() * 100)
	return rv.st.scrollInfo.Render(fmt.Sprintf("%d%% ↕", pct))
}

func renderBody(r *model.Response) string {
	body := r.Body
	if isJSONBody(r) {
		if pretty, ok := prettyJSON(body); ok {
			body = pretty
		}
	}
	return body
}

func renderHeaders(r *model.Response, st styles) string {
	if len(r.Headers) == 0 {
		return st.dim.Render("No headers")
	}
	var b strings.Builder
	for _, h := range r.Headers {
		b.WriteString(st.title.Render(h.Name))
		b.WriteString(st.dim.Render(": "))
		b.WriteString(h.Value)
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// isJSONBody detects JSON via the Content-Type header, falling back to
// sniffing the body so mislabeled JSON responses still get the tree viewer.
func isJSONBody(r *model.Response) bool {
	for _, h := range r.Headers {
		if strings.EqualFold(h.Name, "Content-Type") &&
			strings.Contains(strings.ToLower(h.Value), "json") {
			return true
		}
	}
	trimmed := strings.TrimSpace(r.Body)
	if trimmed == "" || (trimmed[0] != '{' && trimmed[0] != '[') {
		return false
	}
	return json.Valid([]byte(trimmed))
}

func prettyJSON(s string) (string, bool) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(s), "", "  "); err != nil {
		return s, false
	}
	return buf.String(), true
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for x := n / unit; x >= unit; x /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGT"[exp])
}
