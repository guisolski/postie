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

func methods() []string {
	return []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
}

func bodyTypes() []model.BodyType {
	return []model.BodyType{model.BodyNone, model.BodyJSON, model.BodyRaw, model.BodyForm}
}

func authTypes() []model.AuthType {
	return []model.AuthType{model.AuthNone, model.AuthBearer, model.AuthBasic, model.AuthAPIKey}
}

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

func loadEditor(ed reqEditor, r *model.Request) reqEditor {
	ed.method = r.Method
	ed.url.SetValue(r.URL)
	ed.params.SetValue(kvToLines(r.Params, "="))
	ed.headers.SetValue(kvToLines(r.Headers, ": "))
	ed.bodyType = r.Body.Type
	ed.body.SetValue(bodyToText(r.Body))
	ed.authType = r.Auth.Type
	ed.auth.SetValue(authToText(r.Auth))
	return ed
}

func (ed reqEditor) toRequest(name string) *model.Request {
	r := model.NewRequest()
	r.Name = name
	r.Method = ed.method
	r.URL = strings.TrimSpace(ed.url.Value())
	r.Params = linesToKV(ed.params.Value(), "=")
	r.Headers = linesToKV(ed.headers.Value(), ":")
	r.Body = textToBody(ed.bodyType, ed.body.Value())
	r.Auth = textToAuth(ed.authType, ed.auth.Value())
	return r
}

func resizeEditor(ed reqEditor, w, h int) reqEditor {
	ed.width = w
	ed.height = h
	ed.url.Width = w - 12
	areaH := max(h-6, 3)
	for _, a := range []*textarea.Model{&ed.params, &ed.headers, &ed.body, &ed.auth} {
		a.SetWidth(w - 2)
		a.SetHeight(areaH)
	}
	return ed
}

func focusEditor(ed reqEditor, z zone) (reqEditor, tea.Cmd) {
	ed.url.Blur()
	ed.params.Blur()
	ed.headers.Blur()
	ed.body.Blur()
	ed.auth.Blur()

	switch z {
	case zoneURL:
		return ed, ed.url.Focus()
	case zoneParams:
		ed.tab = tabParams
		return ed, ed.params.Focus()
	case zoneHeaders:
		ed.tab = tabHeaders
		return ed, ed.headers.Focus()
	case zoneBody:
		ed.tab = tabBody
		return ed, ed.body.Focus()
	case zoneAuth:
		ed.tab = tabAuth
		return ed, ed.auth.Focus()
	}
	return ed, nil
}

func updateEditor(ed reqEditor, msg tea.Msg, z zone) (reqEditor, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch z {
		case zoneMethod:
			switch km.String() {
			case "up", "k", "shift+up":
				ed.method = cycle(methods(), ed.method, -1)
			case "down", "j", "space", "shift+down":
				ed.method = cycle(methods(), ed.method, 1)
			}
			return ed, nil
		case zoneBody:
			if km.String() == "ctrl+t" {
				ed.bodyType = cycleBody(ed.bodyType)
				return ed, nil
			}
		case zoneAuth:
			if km.String() == "ctrl+t" {
				ed.authType = cycleAuth(ed.authType)
				ed.auth.SetValue(authTemplate(ed.authType))
				return ed, nil
			}
		}
	}

	var cmd tea.Cmd
	switch z {
	case zoneURL:
		ed.url, cmd = ed.url.Update(msg)
	case zoneParams:
		ed.params, cmd = ed.params.Update(msg)
	case zoneHeaders:
		ed.headers, cmd = ed.headers.Update(msg)
	case zoneBody:
		ed.body, cmd = ed.body.Update(msg)
	case zoneAuth:
		ed.auth, cmd = ed.auth.Update(msg)
	}
	return ed, cmd
}

func (ed reqEditor) view(focused bool, activeZone zone) string {
	methodBox := ed.st.method.Background(methodColor(ed.method)).Render(ed.method)
	if activeZone == zoneMethod {
		methodBox = ed.st.selected.Padding(0, 1).Render("▸ " + ed.method)
	}
	urlBox := ed.url.View()
	top := lipgloss.JoinHorizontal(lipgloss.Top, methodBox, " ", urlBox)

	tabs := ed.renderTabs()

	var editor string
	switch ed.tab {
	case tabParams:
		editor = ed.params.View()
	case tabHeaders:
		editor = ed.headers.View()
	case tabBody:
		editor = ed.bodyHeader() + "\n" + ed.body.View()
	case tabAuth:
		editor = ed.authHeader() + "\n" + ed.auth.View()
	}

	content := lipgloss.JoinVertical(lipgloss.Left, top, "", tabs, editor)

	pane := ed.st.paneBlurred
	if focused {
		pane = ed.st.paneFocused
	}
	return pane.Width(ed.width).Height(ed.height).Render(content)
}

func (ed reqEditor) renderTabs() string {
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
	parts := make([]string, 0, len(labels))
	for _, l := range labels {
		if l.tab == ed.tab {
			parts = append(parts, ed.st.tabActive.Render(l.text))
		} else {
			parts = append(parts, ed.st.tabInactive.Render(l.text))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

func (ed reqEditor) bodyHeader() string {
	return ed.st.dim.Render(fmt.Sprintf("type: %s  (ctrl+t to change)", ed.bodyType))
}

func (ed reqEditor) authHeader() string {
	return ed.st.dim.Render(fmt.Sprintf("type: %s  (ctrl+t to change)", ed.authType))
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
	types := bodyTypes()
	for i, b := range types {
		if b == current {
			return types[(i+1)%len(types)]
		}
	}
	return types[0]
}

func cycleAuth(current model.AuthType) model.AuthType {
	types := authTypes()
	for i, a := range types {
		if a == current {
			return types[(i+1)%len(types)]
		}
	}
	return types[0]
}
