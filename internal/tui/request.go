package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/gsolski/postie/internal/model"
)

type (
	editorTab int

	reqEditor struct {
		st     styles
		method string
		url    textinput.Model

		params  textarea.Model
		headers textarea.Model
		body    textarea.Model
		auth    textarea.Model

		bodyType model.BodyType
		authType model.AuthType

		tab    editorTab
		width  int
		height int
	}
)

const (
	tabParams editorTab = iota
	tabHeaders
	tabBody
	tabAuth
)

var (
	methods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

	bodyTypes = []model.BodyType{
		model.BodyNone, model.BodyJSON, model.BodyRaw, model.BodyForm,
	}

	authTypes = []model.AuthType{
		model.AuthNone, model.AuthBearer, model.AuthBasic, model.AuthAPIKey,
	}
)

func newReqEditor(st styles) reqEditor {
	url := textinput.New()
	url.Placeholder = "https://api.example.com/path  (supports {{vars}})"
	url.Prompt = ""

	return reqEditor{
		st:       st,
		method:   "GET",
		url:      url,
		params:   newArea("key=value  (one per line)"),
		headers:  newArea("Header-Name: value  (one per line)"),
		body:     newArea("request body"),
		auth:     newArea("field: value"),
		bodyType: model.BodyNone,
		authType: model.AuthNone,
		tab:      tabBody,
	}
}

func newArea(placeholder string) textarea.Model {
	a := textarea.New()
	a.Placeholder = placeholder
	a.ShowLineNumbers = false
	a.Prompt = ""
	return a
}

func (m *reqEditor) load(r *model.Request) {
	m.method = r.Method
	m.url.SetValue(r.URL)
	m.params.SetValue(kvToLines(r.Params, "="))
	m.headers.SetValue(kvToLines(r.Headers, ": "))
	m.bodyType = r.Body.Type
	m.body.SetValue(bodyToText(r.Body))
	m.authType = r.Auth.Type
	m.auth.SetValue(authToText(r.Auth))
}

func (m *reqEditor) toRequest(name string) *model.Request {
	r := model.NewRequest()
	r.Name = name
	r.Method = m.method
	r.URL = strings.TrimSpace(m.url.Value())
	r.Params = linesToKV(m.params.Value(), "=")
	r.Headers = linesToKV(m.headers.Value(), ":")
	r.Body = textToBody(m.bodyType, m.body.Value())
	r.Auth = textToAuth(m.authType, m.auth.Value())
	return r
}

func (m *reqEditor) setSize(w, h int) {
	m.width = w
	m.height = h
	m.url.Width = w - 12
	areaH := h - 6
	if areaH < 3 {
		areaH = 3
	}
	for _, a := range []*textarea.Model{&m.params, &m.headers, &m.body, &m.auth} {
		a.SetWidth(w - 2)
		a.SetHeight(areaH)
	}
}

func (m *reqEditor) focus(zone zone) tea.Cmd {
	m.url.Blur()
	m.params.Blur()
	m.headers.Blur()
	m.body.Blur()
	m.auth.Blur()

	switch zone {
	case zoneURL:
		return m.url.Focus()
	case zoneParams:
		m.tab = tabParams
		return m.params.Focus()
	case zoneHeaders:
		m.tab = tabHeaders
		return m.headers.Focus()
	case zoneBody:
		m.tab = tabBody
		return m.body.Focus()
	case zoneAuth:
		m.tab = tabAuth
		return m.auth.Focus()
	}
	return nil
}

func (m *reqEditor) update(msg tea.Msg, zone zone) tea.Cmd {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch zone {
		case zoneMethod:
			switch km.String() {
			case "up", "k", "shift+up":
				m.method = cycle(methods, m.method, -1)
			case "down", "j", "space", "shift+down":
				m.method = cycle(methods, m.method, 1)
			}
			return nil
		case zoneBody:
			if km.String() == "ctrl+t" {
				m.bodyType = cycleBody(m.bodyType)
				return nil
			}
		case zoneAuth:
			if km.String() == "ctrl+t" {
				m.authType = cycleAuth(m.authType)
				m.auth.SetValue(authTemplate(m.authType))
				return nil
			}
		}
	}

	var cmd tea.Cmd
	switch zone {
	case zoneURL:
		m.url, cmd = m.url.Update(msg)
	case zoneParams:
		m.params, cmd = m.params.Update(msg)
	case zoneHeaders:
		m.headers, cmd = m.headers.Update(msg)
	case zoneBody:
		m.body, cmd = m.body.Update(msg)
	case zoneAuth:
		m.auth, cmd = m.auth.Update(msg)
	}
	return cmd
}

func (m *reqEditor) view(focused bool, activeZone zone) string {
	methodBox := m.st.method.Render(m.method)
	if activeZone == zoneMethod {
		methodBox = m.st.selected.Padding(0, 1).Render("▸ " + m.method)
	}
	urlBox := m.url.View()
	top := lipgloss.JoinHorizontal(lipgloss.Top, methodBox, " ", urlBox)

	tabs := m.renderTabs(activeZone)

	var editor string
	switch m.tab {
	case tabParams:
		editor = m.params.View()
	case tabHeaders:
		editor = m.headers.View()
	case tabBody:
		editor = m.bodyHeader() + "\n" + m.body.View()
	case tabAuth:
		editor = m.authHeader() + "\n" + m.auth.View()
	}

	content := lipgloss.JoinVertical(lipgloss.Left, top, "", tabs, editor)

	pane := m.st.paneBlurred
	if focused {
		pane = m.st.paneFocused
	}
	return pane.Width(m.width).Height(m.height).Render(content)
}

func (m *reqEditor) renderTabs(activeZone zone) string {
	labels := []struct {
		tab  editorTab
		zone zone
		text string
	}{
		{tabParams, zoneParams, "Params"},
		{tabHeaders, zoneHeaders, "Headers"},
		{tabBody, zoneBody, "Body"},
		{tabAuth, zoneAuth, "Auth"},
	}
	var parts []string
	for _, l := range labels {
		if l.tab == m.tab {
			parts = append(parts, m.st.tabActive.Render(l.text))
		} else {
			parts = append(parts, m.st.tabInactive.Render(l.text))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

func (m *reqEditor) bodyHeader() string {
	return m.st.dim.Render(fmt.Sprintf("type: %s  (ctrl+t to change)", m.bodyType))
}

func (m *reqEditor) authHeader() string {
	return m.st.dim.Render(fmt.Sprintf("type: %s  (ctrl+t to change)", m.authType))
}

func cycle(items []string, current string, dir int) string {
	idx := 0
	for i, it := range items {
		if it == current {
			idx = i
			break
		}
	}
	idx = (idx + dir + len(items)) % len(items)
	return items[idx]
}

func cycleBody(current model.BodyType) model.BodyType {
	for i, b := range bodyTypes {
		if b == current {
			return bodyTypes[(i+1)%len(bodyTypes)]
		}
	}
	return bodyTypes[0]
}

func cycleAuth(current model.AuthType) model.AuthType {
	for i, a := range authTypes {
		if a == current {
			return authTypes[(i+1)%len(authTypes)]
		}
	}
	return authTypes[0]
}
