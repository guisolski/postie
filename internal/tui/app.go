package tui

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/gsolski/postie/internal/httpclient"
	"github.com/gsolski/postie/internal/model"
	"github.com/gsolski/postie/internal/store"
	"github.com/gsolski/postie/internal/vars"
)

type (
	zone int

	// Model is the root Bubble Tea model coordinating every pane and modal.
	Model struct {
		store  *store.Store
		client *httpclient.Client
		keys   keyMap
		st     styles
		help   help.Model

		collections []*model.Collection
		envs        []*model.Environment
		activeEnv   int
		history     []*model.HistoryEntry

		current *model.Request
		curCol  int
		curReq  int

		zone      zone
		editor    reqEditor
		sidebar   sidebar
		response  respView
		modal     modalKind
		curlModal curlModal
		envModal  envModal

		width  int
		height int
		status string
	}
)

const (
	zoneSidebar zone = iota
	zoneMethod
	zoneURL
	zoneParams
	zoneHeaders
	zoneBody
	zoneAuth
	zoneResponse

	sidebarWidth = 34
	sendTimeout  = 60 * time.Second
)

var zoneOrder = []zone{
	zoneSidebar, zoneMethod, zoneURL,
	zoneParams, zoneHeaders, zoneBody, zoneAuth,
	zoneResponse,
}

// New builds the root model backed by the given store and HTTP client.
func New(s *store.Store, client *httpclient.Client) Model {
	st := newStyles()
	return Model{
		store:     s,
		client:    client,
		keys:      defaultKeyMap(),
		st:        st,
		help:      help.New(),
		activeEnv: -1,
		current:   model.NewRequest(),
		curCol:    -1,
		curReq:    -1,
		zone:      zoneURL,
		editor:    newReqEditor(st),
		sidebar:   newSidebar(st),
		response:  newRespView(st),
		status:    "Welcome to postie · F1 help · F2 import curl",
	}
}

// Init loads persisted data and starts the editor focus.
func (m Model) Init() tea.Cmd {
	m.editor.load(m.current)
	return tea.Batch(m.loadDataCmd(), m.editor.focus(m.zone))
}

func (m Model) loadDataCmd() tea.Cmd {
	return func() tea.Msg {
		cols, err := m.store.ListCollections()
		if err != nil {
			return errMsg{err}
		}
		envs, err := m.store.LoadEnvironments()
		if err != nil {
			return errMsg{err}
		}
		hist, err := m.store.LoadHistory()
		if err != nil {
			return errMsg{err}
		}
		return dataLoadedMsg{collections: cols, envs: envs, history: hist}
	}
}

// Update is the central event handler.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.layout()
		return m, nil

	case dataLoadedMsg:
		m.collections = msg.collections
		m.envs = msg.envs
		m.history = msg.history
		m.sidebar.setCollections(m.collections)
		return m, nil

	case responseMsg:
		m.response.setResponse(msg.resp)
		m.status = "done"
		return m, m.recordHistoryCmd(msg.resp)

	case errMsg:
		m.response.setError(msg.err)
		m.status = "error: " + msg.err.Error()
		return m, nil

	case statusMsg:
		m.status = msg.text
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, m.routeToFocused(msg)
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.modal != modalNone {
		return m.updateModal(msg)
	}

	switch {
	case key.Matches(msg, m.keys.Quit):
		return m, tea.Quit
	case key.Matches(msg, m.keys.NextZone):
		return m, m.cycleZone(1)
	case key.Matches(msg, m.keys.PrevZone):
		return m, m.cycleZone(-1)
	case key.Matches(msg, m.keys.Send):
		return m, m.send()
	case key.Matches(msg, m.keys.Save):
		return m, m.saveCurrent()
	case key.Matches(msg, m.keys.ImportCurl):
		m.modal = modalCurl
		m.curlModal = newCurlModal(m.st)
		return m, nil
	case key.Matches(msg, m.keys.Env):
		m.modal = modalEnv
		m.envModal = newEnvModal(m.st, m.envs, m.activeEnv)
		return m, nil
	case key.Matches(msg, m.keys.NewRequest):
		return m, m.newRequest()
	case key.Matches(msg, m.keys.Help):
		m.help.ShowAll = !m.help.ShowAll
		m.layout()
		return m, nil
	}

	if m.zone == zoneSidebar && msg.String() == "enter" {
		return m, m.loadSelected()
	}

	return m, m.routeToFocused(msg)
}

func (m Model) routeToFocused(msg tea.Msg) tea.Cmd {
	switch m.zone {
	case zoneSidebar:
		return m.sidebar.update(msg)
	case zoneResponse:
		return m.response.update(msg)
	default:
		return m.editor.update(msg, m.zone)
	}
}

func (m Model) updateModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.modal {
	case modalCurl:
		cmd, req, done := m.curlModal.update(msg)
		if done {
			m.modal = modalNone
			if req != nil {
				m.current = req
				m.curCol, m.curReq = -1, -1
				m.editor.load(req)
				m.status = "imported curl → " + req.Method + " " + req.URL
				return m, m.editor.focus(m.zone)
			}
		}
		return m, cmd

	case modalEnv:
		cmd, action := m.envModal.update(msg)
		if action.changed {
			m.envs = m.envModal.envs
			cmd = tea.Batch(cmd, m.saveEnvsCmd())
		}
		if action.activateSet {
			m.activeEnv = action.activeIdx
			m.status = "environment: " + m.activeEnvName()
		}
		if action.close {
			m.modal = modalNone
		}
		return m, cmd
	}
	return m, nil
}

func (m *Model) cycleZone(dir int) tea.Cmd {
	idx := 0
	for i, z := range zoneOrder {
		if z == m.zone {
			idx = i
			break
		}
	}
	m.zone = zoneOrder[(idx+dir+len(zoneOrder))%len(zoneOrder)]
	return m.editor.focus(m.zone)
}

func (m *Model) loadSelected() tea.Cmd {
	it, ok := m.sidebar.selected()
	if !ok {
		return nil
	}
	m.current = it.request
	m.curCol = it.colIdx
	m.curReq = it.reqIdx
	m.editor.load(it.request)
	m.zone = zoneURL
	m.status = "loaded " + it.request.Name
	return m.editor.focus(m.zone)
}

func (m *Model) newRequest() tea.Cmd {
	m.current = model.NewRequest()
	m.curCol, m.curReq = -1, -1
	m.editor.load(m.current)
	m.zone = zoneURL
	m.status = "new request"
	return m.editor.focus(m.zone)
}

func (m *Model) send() tea.Cmd {
	req := m.editor.toRequest(m.current.Name)
	m.current = req
	resolved := m.resolve(req)
	m.response.sending = true
	m.response.refresh()
	m.status = "sending " + resolved.Method + " " + resolved.URL

	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
		defer cancel()
		resp, err := client.Send(ctx, resolved)
		if err != nil {
			return errMsg{err}
		}
		return responseMsg{resp: resp}
	}
}

func (m *Model) resolve(req *model.Request) *model.Request {
	var colVars map[string]string
	if m.curCol >= 0 && m.curCol < len(m.collections) {
		colVars = m.collections[m.curCol].Vars
	}
	var env *model.Environment
	if m.activeEnv >= 0 && m.activeEnv < len(m.envs) {
		env = m.envs[m.activeEnv]
	}
	scope := vars.NewScope(colVars, env)

	out := *req
	out.URL = scope.Expand(req.URL)
	out.Headers = scope.ExpandKeyValues(req.Headers)
	out.Params = scope.ExpandKeyValues(req.Params)
	out.Body = resolveBody(scope, req.Body)
	out.Auth = resolveAuth(scope, req.Auth)
	return &out
}

func resolveBody(scope vars.Scope, b model.Body) model.Body {
	switch b.Type {
	case model.BodyForm:
		return model.Body{Type: b.Type, Form: scope.ExpandKeyValues(b.Form)}
	default:
		return model.Body{Type: b.Type, Raw: scope.Expand(b.Raw)}
	}
}

func resolveAuth(scope vars.Scope, a model.Auth) model.Auth {
	a.Token = scope.Expand(a.Token)
	a.Username = scope.Expand(a.Username)
	a.Password = scope.Expand(a.Password)
	a.KeyName = scope.Expand(a.KeyName)
	a.KeyValue = scope.Expand(a.KeyValue)
	return a
}

func (m *Model) saveCurrent() tea.Cmd {
	req := m.editor.toRequest(m.current.Name)
	m.current = req

	col := m.targetCollection()
	if m.curReq >= 0 && m.curReq < len(col.Requests) {
		col.Requests[m.curReq] = req
	} else {
		col.Requests = append(col.Requests, req)
		m.curReq = len(col.Requests) - 1
	}
	m.sidebar.setCollections(m.collections)

	colName := col.Name
	s := m.store
	return func() tea.Msg {
		if err := s.SaveCollection(col); err != nil {
			return errMsg{err}
		}
		return statusMsg{text: "saved to " + colName}
	}
}

func (m *Model) targetCollection() *model.Collection {
	if m.curCol >= 0 && m.curCol < len(m.collections) {
		return m.collections[m.curCol]
	}
	for i, c := range m.collections {
		if c.Name == "Default" {
			m.curCol = i
			return c
		}
	}
	col := model.NewCollection("Default")
	m.collections = append(m.collections, col)
	m.curCol = len(m.collections) - 1
	return col
}

func (m *Model) recordHistoryCmd(resp *model.Response) tea.Cmd {
	entry := &model.HistoryEntry{
		When:       time.Now(),
		Method:     m.current.Method,
		URL:        m.current.URL,
		StatusCode: resp.StatusCode,
		Duration:   resp.Duration,
		Request:    m.current,
	}
	m.history = append([]*model.HistoryEntry{entry}, m.history...)
	s := m.store
	return func() tea.Msg {
		if err := s.AppendHistory(entry); err != nil {
			return errMsg{err}
		}
		return nil
	}
}

func (m *Model) saveEnvsCmd() tea.Cmd {
	envs := m.envs
	s := m.store
	return func() tea.Msg {
		if err := s.SaveEnvironments(envs); err != nil {
			return errMsg{err}
		}
		return nil
	}
}

func (m *Model) activeEnvName() string {
	if m.activeEnv < 0 || m.activeEnv >= len(m.envs) {
		return "None"
	}
	return m.envs[m.activeEnv].Name
}

func (m *Model) layout() {
	bodyH := m.height - 2
	if bodyH < 6 {
		bodyH = 6
	}
	rightW := m.width - sidebarWidth
	if rightW < 20 {
		rightW = 20
	}
	editorH := bodyH * 55 / 100
	responseH := bodyH - editorH

	m.sidebar.setSize(sidebarWidth, bodyH)
	m.editor.setSize(rightW-2, editorH-2)
	m.response.setSize(rightW-2, responseH-2)
}

// View renders the full interface.
func (m Model) View() string {
	if m.width == 0 {
		return "loading…"
	}

	switch m.modal {
	case modalCurl:
		return m.curlModal.view(m.width, m.height)
	case modalEnv:
		return m.envModal.view(m.width, m.height)
	}

	left := m.sidebar.view(m.zone == zoneSidebar)
	editorFocused := m.zone >= zoneMethod && m.zone <= zoneAuth
	right := lipgloss.JoinVertical(lipgloss.Left,
		m.editor.view(editorFocused, m.zone),
		m.response.view(m.zone == zoneResponse),
	)
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, right)

	return lipgloss.JoinVertical(lipgloss.Left,
		body,
		m.statusBar(),
		m.help.View(m.keys),
	)
}

func (m Model) statusBar() string {
	env := m.st.title.Render("env:" + m.activeEnvName())
	return m.st.statusBar.Width(m.width).Render(
		fmt.Sprintf("%s  %s", env, m.status),
	)
}
