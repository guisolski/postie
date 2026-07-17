package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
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
		store   *store.Store
		client  *httpclient.Client
		keys    keyMap
		st      styles
		help    help.Model
		spinner spinner.Model

		collections []*model.Collection
		envs        []*model.Environment
		activeEnv   int
		history     []*model.HistoryEntry

		current *model.Request
		curCol  int
		curReq  int

		zone      zone
		zoomResp  bool
		sbHidden  bool
		editor    reqEditor
		sidebar   sidebar
		response  respView
		modal     modalKind
		curlModal curlModal
		envModal  envModal
		confirm   confirmModal
		prompt    promptModal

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

	zoneCount = int(zoneResponse) + 1

	sidebarWidth = 34
	sendTimeout  = 60 * time.Second
)

// New builds the root model backed by the given store and HTTP client.
func New(s *store.Store, client *httpclient.Client) Model {
	st := newStyles()
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(colorAccent)
	m := Model{
		store:     s,
		client:    client,
		keys:      defaultKeyMap(),
		st:        st,
		help:      newHelpModel(),
		spinner:   sp,
		activeEnv: -1,
		current:   model.NewRequest(),
		curCol:    -1,
		curReq:    -1,
		zone:      zoneURL,
		editor:    newReqEditor(st),
		sidebar:   newSidebar(st),
		response:  newRespView(st),
		status:    "Welcome to postie · ? help · ctrl+r send",
	}
	m.editor = loadEditor(m.editor, m.current)
	m.editor, _ = focusEditor(m.editor, m.zone)
	return m
}

// Init loads persisted data and starts the input cursor blink.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.loadDataCmd(), textinput.Blink)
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
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m = layout(m)
		return m, nil

	case dataLoadedMsg:
		m.collections = msg.collections
		m.envs = msg.envs
		m.history = msg.history
		m.sidebar = setCollections(m.sidebar, m.collections)
		return m, nil

	case responseMsg:
		m.response = setResponse(m.response, msg.resp)
		m.status = "done"
		m, cmd = recordHistoryCmd(m, msg.resp)
		return m, cmd

	case errMsg:
		m.response = setError(m.response, msg.err)
		m.status = "error: " + msg.err.Error()
		return m, nil

	case statusMsg:
		m.status = msg.text
		return m, nil

	case spinner.TickMsg:
		if !m.response.sending {
			return m, nil
		}
		m.spinner, cmd = m.spinner.Update(msg)
		m.response = setSpinner(m.response, m.spinner.View())
		return m, cmd

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	m, cmd = routeToFocused(m, msg)
	return m, cmd
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.modal != modalNone {
		return m.updateModal(msg)
	}

	var cmd tea.Cmd
	switch {
	case key.Matches(msg, m.keys.Quit):
		return m, tea.Quit
	case key.Matches(msg, m.keys.NextZone):
		m, cmd = cycleZone(m, 1)
		return m, cmd
	case key.Matches(msg, m.keys.PrevZone):
		m, cmd = cycleZone(m, -1)
		return m, cmd
	case key.Matches(msg, m.keys.Send):
		m, cmd = send(m)
		return m, cmd
	case key.Matches(msg, m.keys.Save):
		m, cmd = saveCurrent(m)
		return m, cmd
	case key.Matches(msg, m.keys.ImportCurl):
		m.modal = modalCurl
		m.curlModal = newCurlModal(m.st)
		return m, nil
	case key.Matches(msg, m.keys.Env):
		m.modal = modalEnv
		m.envModal = newEnvModal(m.st, m.envs, m.activeEnv)
		return m, nil
	case key.Matches(msg, m.keys.NewRequest):
		m, cmd = newRequest(m)
		return m, cmd
	case key.Matches(msg, m.keys.SidebarHide):
		m.sbHidden = !m.sbHidden
		if m.sbHidden && m.zone == zoneSidebar {
			m.zone = zoneURL
			m.editor, cmd = focusEditor(m.editor, m.zone)
		}
		m = layout(m)
		return m, cmd
	case key.Matches(msg, m.keys.Help) && (m.zone == zoneSidebar || m.zone == zoneResponse) && !m.response.inputActive():
		m.help.ShowAll = !m.help.ShowAll
		m = layout(m)
		return m, nil
	}

	if m.zone == zoneSidebar {
		if m2, cmd2, handled := sidebarKey(m, msg); handled {
			return m2, cmd2
		}
	}
	if m.zone == zoneResponse {
		if m2, cmd2, handled := responseKey(m, msg); handled {
			return m2, cmd2
		}
	}

	m, cmd = routeToFocused(m, msg)
	return m, cmd
}

func sidebarKey(m Model, msg tea.KeyMsg) (Model, tea.Cmd, bool) {
	switch msg.String() {
	case "enter":
		row, ok := m.sidebar.selected()
		if !ok {
			return m, nil, true
		}
		if row.kind == rowCollection {
			m.sidebar = toggleSelected(m.sidebar)
			return m, nil, true
		}
		m2, cmd := loadSelected(m)
		return m2, cmd, true
	case "d":
		row, ok := m.sidebar.selected()
		if !ok {
			return m, nil, true
		}
		if row.kind != rowRequest {
			m.status = "select a request to delete"
			return m, nil, true
		}
		m.modal = modalConfirm
		m.confirm = newConfirmModal(m.st, row)
		return m, nil, true
	case "r":
		row, ok := m.sidebar.selected()
		if !ok || row.kind != rowRequest {
			m.status = "select a request to rename"
			return m, nil, true
		}
		var cmd tea.Cmd
		m.modal = modalPrompt
		m.prompt, cmd = newPromptModal(m.st, promptRename, row)
		return m, cmd, true
	case "c":
		var cmd tea.Cmd
		m.modal = modalPrompt
		m.prompt, cmd = newPromptModal(m.st, promptNewCollection, sidebarRow{})
		return m, cmd, true
	}
	return m, nil, false
}

func responseKey(m Model, msg tea.KeyMsg) (Model, tea.Cmd, bool) {
	if m.response.inputActive() {
		return m, nil, false
	}
	switch msg.String() {
	case "z":
		m.zoomResp = !m.zoomResp
		m = layout(m)
		return m, nil, true
	case "esc":
		if m.zoomResp {
			m.zoomResp = false
			m = layout(m)
			return m, nil, true
		}
	}
	return m, nil, false
}

func routeToFocused(m Model, msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	switch m.zone {
	case zoneSidebar:
		m.sidebar, cmd = updateSidebar(m.sidebar, msg)
	case zoneResponse:
		m.response, cmd = updateResp(m.response, msg)
	default:
		m.editor, cmd = updateEditor(m.editor, msg, m.zone)
	}
	return m, cmd
}

func (m Model) updateModal(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.modal {
	case modalCurl:
		var (
			cmd  tea.Cmd
			req  *model.Request
			done bool
		)
		m.curlModal, cmd, req, done = updateCurlModal(m.curlModal, msg)
		if done {
			m.modal = modalNone
			if req != nil {
				m.current = req
				m.curCol, m.curReq = -1, -1
				m.editor = loadEditor(m.editor, req)
				m.status = "imported curl → " + req.Method + " " + req.URL
				m.editor, cmd = focusEditor(m.editor, m.zone)
				return m, cmd
			}
		}
		return m, cmd

	case modalEnv:
		var (
			cmd    tea.Cmd
			action envAction
		)
		m.envModal, cmd, action = updateEnvModal(m.envModal, msg)
		if action.changed {
			m.envs = m.envModal.envs
			cmd = tea.Batch(cmd, saveEnvsCmd(m))
		}
		if action.activateSet {
			m.activeEnv = action.activeIdx
			m.status = "environment: " + m.activeEnvName()
		}
		if action.close {
			m.modal = modalNone
		}
		return m, cmd

	case modalConfirm:
		var accepted, done bool
		m.confirm, accepted, done = updateConfirmModal(m.confirm, msg)
		if !done {
			return m, nil
		}
		m.modal = modalNone
		if !accepted {
			return m, nil
		}
		return applyDeleteRequest(m, m.confirm.colIdx, m.confirm.reqIdx)

	case modalPrompt:
		var (
			cmd   tea.Cmd
			value string
			done  bool
		)
		m.prompt, cmd, value, done = updatePromptModal(m.prompt, msg)
		if !done {
			return m, cmd
		}
		if value == "" {
			m.modal = modalNone
			return m, nil
		}
		if m.prompt.kind == promptRename {
			m.modal = modalNone
			return applyRenameRequest(m, m.prompt.colIdx, m.prompt.reqIdx, value)
		}
		if hasCollection(m.collections, value) {
			m.prompt.errMsg = "collection already exists"
			return m, nil
		}
		m.modal = modalNone
		return applyNewCollection(m, value)
	}
	return m, nil
}

func cycleZone(m Model, dir int) (Model, tea.Cmd) {
	m.zone = zone((int(m.zone) + dir + zoneCount) % zoneCount)
	if m.sbHidden && m.zone == zoneSidebar {
		m.zone = zone((int(m.zone) + dir + zoneCount) % zoneCount)
	}
	if m.zoomResp {
		m.zoomResp = false
		m = layout(m)
	}
	var cmd tea.Cmd
	m.editor, cmd = focusEditor(m.editor, m.zone)
	return m, cmd
}

func loadSelected(m Model) (Model, tea.Cmd) {
	it, ok := m.sidebar.selected()
	if !ok {
		return m, nil
	}
	m.current = it.request
	m.curCol = it.colIdx
	m.curReq = it.reqIdx
	m.editor = loadEditor(m.editor, it.request)
	m.zone = zoneURL
	m.status = "loaded " + it.request.Name
	var cmd tea.Cmd
	m.editor, cmd = focusEditor(m.editor, m.zone)
	return m, cmd
}

func newRequest(m Model) (Model, tea.Cmd) {
	m.current = model.NewRequest()
	m.curCol, m.curReq = -1, -1
	m.editor = loadEditor(m.editor, m.current)
	m.zone = zoneURL
	m.status = "new request"
	var cmd tea.Cmd
	m.editor, cmd = focusEditor(m.editor, m.zone)
	return m, cmd
}

func send(m Model) (Model, tea.Cmd) {
	req := m.editor.toRequest(m.current.Name)
	m.current = req
	resolved := resolve(m, req)
	m.response.sending = true
	m.response = setSpinner(m.response, m.spinner.View())
	m.status = "sending " + resolved.Method + " " + resolved.URL

	client := m.client
	sendCmd := func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), sendTimeout)
		defer cancel()
		resp, err := client.Send(ctx, resolved)
		if err != nil {
			return errMsg{err}
		}
		return responseMsg{resp: resp}
	}

	m.zone = zoneResponse
	var focusCmd tea.Cmd
	m.editor, focusCmd = focusEditor(m.editor, zoneResponse)
	return m, tea.Batch(m.spinner.Tick, sendCmd, focusCmd)
}

func resolve(m Model, req *model.Request) *model.Request {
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

func saveCurrent(m Model) (Model, tea.Cmd) {
	req := m.editor.toRequest(m.current.Name)
	m.current = req

	var col *model.Collection
	m, col = targetCollection(m)
	if m.curReq >= 0 && m.curReq < len(col.Requests) {
		col.Requests[m.curReq] = req
	} else {
		col.Requests = append(col.Requests, req)
		m.curReq = len(col.Requests) - 1
	}
	m.sidebar = setCollections(m.sidebar, m.collections)

	colName := col.Name
	s := m.store
	return m, func() tea.Msg {
		if err := s.SaveCollection(col); err != nil {
			return errMsg{err}
		}
		return statusMsg{text: "saved to " + colName}
	}
}

func targetCollection(m Model) (Model, *model.Collection) {
	if m.curCol >= 0 && m.curCol < len(m.collections) {
		return m, m.collections[m.curCol]
	}
	for i, c := range m.collections {
		if c.Name == "Default" {
			m.curCol = i
			return m, c
		}
	}
	col := model.NewCollection("Default")
	m.collections = append(m.collections, col)
	m.curCol = len(m.collections) - 1
	return m, col
}

func recordHistoryCmd(m Model, resp *model.Response) (Model, tea.Cmd) {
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
	return m, func() tea.Msg {
		if err := s.AppendHistory(entry); err != nil {
			return errMsg{err}
		}
		return nil
	}
}

func saveEnvsCmd(m Model) tea.Cmd {
	envs := m.envs
	s := m.store
	return func() tea.Msg {
		if err := s.SaveEnvironments(envs); err != nil {
			return errMsg{err}
		}
		return nil
	}
}

func (m Model) activeEnvName() string {
	if m.activeEnv < 0 || m.activeEnv >= len(m.envs) {
		return "None"
	}
	return m.envs[m.activeEnv].Name
}

func layout(m Model) Model {
	m.help.Width = m.width
	helpH := lipgloss.Height(m.help.View(zoneHelp(m)))
	bodyH := max(m.height-2-helpH, 6)
	sbW := sidebarWidth
	if m.sbHidden {
		sbW = 0
	}
	rightW := max(m.width-sbW, 20)
	editorH := bodyH * 45 / 100
	responseH := bodyH - editorH

	m.sidebar = resizeSidebar(m.sidebar, sidebarWidth, bodyH)
	m.editor = resizeEditor(m.editor, rightW-2, editorH-2)
	if m.zoomResp {
		m.response = resizeResp(m.response, m.width-2, bodyH-2)
	} else {
		m.response = resizeResp(m.response, rightW-2, responseH-2)
	}
	return m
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
	case modalConfirm:
		return m.confirm.view(m.width, m.height)
	case modalPrompt:
		return m.prompt.view(m.width, m.height)
	}

	var body string
	if m.zoomResp {
		body = m.response.view(true)
	} else {
		editorFocused := m.zone >= zoneMethod && m.zone <= zoneAuth
		right := lipgloss.JoinVertical(lipgloss.Left,
			m.editor.view(editorFocused, m.zone),
			m.response.view(m.zone == zoneResponse),
		)
		if m.sbHidden {
			body = right
		} else {
			left := m.sidebar.view(m.zone == zoneSidebar)
			body = lipgloss.JoinHorizontal(lipgloss.Top, left, right)
		}
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		m.header(),
		body,
		m.statusBar(),
		m.help.View(zoneHelp(m)),
	)
}

func (m Model) header() string {
	title := m.st.title.Render("postie")
	method := lipgloss.NewStyle().Bold(true).
		Foreground(methodColor(m.editor.method)).Render(m.editor.method)
	name := m.current.Name
	if name == "" {
		name = "untitled"
	}
	left := fmt.Sprintf(" %s  %s %s", title, method, m.st.dim.Render(name))
	right := m.st.dim.Render("env:") + m.st.title.Render(m.activeEnvName()) + " "

	gap := max(m.width-lipgloss.Width(left)-lipgloss.Width(right), 1)
	return left + strings.Repeat(" ", gap) + right
}

func (m Model) statusBar() string {
	bar := fmt.Sprintf(" env: %s   %s", m.activeEnvName(), m.status)
	return m.st.statusBar.Width(m.width).Render(bar)
}
