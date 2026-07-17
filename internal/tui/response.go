package tui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/gsolski/postie/internal/model"
)

type respView struct {
	st      styles
	vp      viewport.Model
	resp    *model.Response
	err     error
	sending bool
	width   int
	height  int
}

func newRespView(st styles) respView {
	return respView{st: st, vp: viewport.New(0, 0)}
}

func (m *respView) setSize(w, h int) {
	m.width = w
	m.height = h
	m.vp.Width = w - 2
	m.vp.Height = h - 4
	m.refresh()
}

func (m *respView) setResponse(r *model.Response) {
	m.resp = r
	m.err = nil
	m.sending = false
	m.refresh()
}

func (m *respView) setError(err error) {
	m.err = err
	m.resp = nil
	m.sending = false
	m.refresh()
}

func (m *respView) update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	return cmd
}

func (m *respView) refresh() {
	switch {
	case m.sending:
		m.vp.SetContent(m.st.dim.Render("sending…"))
	case m.err != nil:
		m.vp.SetContent(m.st.statusErr.Render("Error: " + m.err.Error()))
	case m.resp != nil:
		m.vp.SetContent(renderBody(m.resp))
	default:
		m.vp.SetContent(m.st.dim.Render("No response yet. Press F5 to send."))
	}
}

func (m *respView) view(focused bool) string {
	pane := m.st.paneBlurred
	if focused {
		pane = m.st.paneFocused
	}
	status := m.statusLine()
	content := lipgloss.JoinVertical(lipgloss.Left, status, m.vp.View())
	return pane.Width(m.width).Height(m.height).Render(content)
}

func (m *respView) statusLine() string {
	if m.resp == nil {
		return m.st.title.Render("Response")
	}
	color := m.st.statusOK
	if m.resp.StatusCode >= 400 || m.resp.StatusCode == 0 {
		color = m.st.statusErr
	}
	return fmt.Sprintf("%s  %s  %s",
		color.Render(m.resp.Status),
		m.st.dim.Render(m.resp.Duration.Round(1e6).String()),
		m.st.dim.Render(humanSize(m.resp.Size)),
	)
}

func renderBody(r *model.Response) string {
	body := r.Body
	if isJSON(r) {
		if pretty, ok := prettyJSON(body); ok {
			body = pretty
		}
	}
	var headers strings.Builder
	for _, h := range r.Headers {
		fmt.Fprintf(&headers, "%s: %s\n", h.Name, h.Value)
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Foreground(colorMuted).Render(strings.TrimRight(headers.String(), "\n")),
		"",
		body,
	)
}

func isJSON(r *model.Response) bool {
	for _, h := range r.Headers {
		if strings.EqualFold(h.Name, "Content-Type") {
			return strings.Contains(strings.ToLower(h.Value), "json")
		}
	}
	return false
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
