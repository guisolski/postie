package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/gsolski/postie/internal/model"
)

type (
	promptKind int

	confirmModal struct {
		st       styles
		question string
		colIdx   int
		reqIdx   int
	}

	promptModal struct {
		st     styles
		kind   promptKind
		title  string
		input  textinput.Model
		colIdx int
		reqIdx int
		errMsg string
	}
)

const (
	promptRename promptKind = iota
	promptNewCollection
)

func newConfirmModal(st styles, row sidebarRow) confirmModal {
	return confirmModal{
		st:       st,
		question: fmt.Sprintf("Delete request %q from %s?", requestName(row.request), row.col),
		colIdx:   row.colIdx,
		reqIdx:   row.reqIdx,
	}
}

func newPromptModal(st styles, kind promptKind, row sidebarRow) (promptModal, tea.Cmd) {
	pm := promptModal{
		st:     st,
		kind:   kind,
		input:  textinput.New(),
		colIdx: row.colIdx,
		reqIdx: row.reqIdx,
	}
	switch kind {
	case promptRename:
		pm.title = "Rename request"
		pm.input.SetValue(requestName(row.request))
		pm.input.CursorEnd()
	case promptNewCollection:
		pm.title = "New collection"
		pm.input.Placeholder = "collection name"
	}
	return pm, pm.input.Focus()
}

func updateConfirmModal(cm confirmModal, km tea.KeyMsg) (confirmModal, bool, bool) {
	switch km.String() {
	case "y", "enter":
		return cm, true, true
	case "n", "esc":
		return cm, false, true
	}
	return cm, false, false
}

func updatePromptModal(pm promptModal, km tea.KeyMsg) (promptModal, tea.Cmd, string, bool) {
	switch km.String() {
	case "esc":
		return pm, nil, "", true
	case "enter":
		return pm, nil, strings.TrimSpace(pm.input.Value()), true
	}
	var cmd tea.Cmd
	pm.input, cmd = pm.input.Update(km)
	return pm, cmd, "", false
}

func (cm confirmModal) view(width, height int) string {
	body := []string{
		cm.st.title.Render("Confirm"),
		"",
		cm.question,
		"",
		cm.st.dim.Render("y confirm · n/esc cancel"),
	}
	box := cm.st.modal.Render(lipgloss.JoinVertical(lipgloss.Left, body...))
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}

func (pm promptModal) view(width, height int) string {
	body := []string{
		pm.st.title.Render(pm.title),
		"",
		pm.input.View(),
		"",
		pm.st.dim.Render("Enter confirm · Esc cancel"),
	}
	if pm.errMsg != "" {
		body = append(body, pm.st.statusErr.Render(pm.errMsg))
	}
	box := pm.st.modal.Render(lipgloss.JoinVertical(lipgloss.Left, body...))
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}

func applyDeleteRequest(m Model, colIdx, reqIdx int) (Model, tea.Cmd) {
	if colIdx < 0 || colIdx >= len(m.collections) {
		return m, nil
	}
	col := m.collections[colIdx]
	if reqIdx < 0 || reqIdx >= len(col.Requests) {
		return m, nil
	}
	name := requestName(col.Requests[reqIdx])
	col.Requests = append(col.Requests[:reqIdx], col.Requests[reqIdx+1:]...)
	switch {
	case m.curCol == colIdx && m.curReq == reqIdx:
		m.curCol, m.curReq = -1, -1
	case m.curCol == colIdx && m.curReq > reqIdx:
		m.curReq--
	}
	m.sidebar = setCollections(m.sidebar, m.collections)
	m.status = "deleted " + name
	s := m.store
	return m, func() tea.Msg {
		if err := s.SaveCollection(col); err != nil {
			return errMsg{err}
		}
		return nil
	}
}

func applyRenameRequest(m Model, colIdx, reqIdx int, name string) (Model, tea.Cmd) {
	if colIdx < 0 || colIdx >= len(m.collections) {
		return m, nil
	}
	col := m.collections[colIdx]
	if reqIdx < 0 || reqIdx >= len(col.Requests) {
		return m, nil
	}
	col.Requests[reqIdx].Name = name
	m.sidebar = setCollections(m.sidebar, m.collections)
	m.status = "renamed to " + name
	s := m.store
	return m, func() tea.Msg {
		if err := s.SaveCollection(col); err != nil {
			return errMsg{err}
		}
		return nil
	}
}

// hasCollection matches names case-insensitively, approximating the
// store's slug-based filename collision.
func hasCollection(cols []*model.Collection, name string) bool {
	for _, c := range cols {
		if strings.EqualFold(strings.TrimSpace(c.Name), strings.TrimSpace(name)) {
			return true
		}
	}
	return false
}

func applyNewCollection(m Model, name string) (Model, tea.Cmd) {
	col := model.NewCollection(name)
	m.collections = append(m.collections, col)
	m = sortCollections(m)
	m.sidebar = setCollections(m.sidebar, m.collections)
	m.sidebar = focusCollection(m.sidebar, name)
	m.status = "created collection " + name
	s := m.store
	return m, func() tea.Msg {
		if err := s.SaveCollection(col); err != nil {
			return errMsg{err}
		}
		return nil
	}
}

// sortCollections keeps the in-memory order aligned with ListCollections
// (sorted by name) so the sidebar doesn't reorder on the next start.
func sortCollections(m Model) Model {
	var cur *model.Collection
	if m.curCol >= 0 && m.curCol < len(m.collections) {
		cur = m.collections[m.curCol]
	}
	sort.Slice(m.collections, func(i, j int) bool {
		return m.collections[i].Name < m.collections[j].Name
	})
	if cur != nil {
		for i, c := range m.collections {
			if c == cur {
				m.curCol = i
				break
			}
		}
	}
	return m
}
