package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/gsolski/postie/internal/model"
)

type (
	requestItem struct {
		colIdx  int
		reqIdx  int
		col     string
		request *model.Request
	}

	sidebar struct {
		st     styles
		list   list.Model
		width  int
		height int
	}
)

func (i requestItem) Title() string {
	return fmt.Sprintf("%-6s %s", i.request.Method, i.request.Name)
}

func (i requestItem) Description() string { return i.col }

func (i requestItem) FilterValue() string {
	return i.request.Name + " " + i.col
}

func newSidebar(st styles) sidebar {
	delegate := list.NewDefaultDelegate()
	l := list.New(nil, delegate, 0, 0)
	l.Title = "Collections"
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)
	return sidebar{st: st, list: l}
}

func (m *sidebar) setSize(w, h int) {
	m.width = w
	m.height = h
	m.list.SetSize(w-2, h-2)
}

func (m *sidebar) setCollections(cols []*model.Collection) {
	var items []list.Item
	for ci, c := range cols {
		for ri, r := range c.Requests {
			items = append(items, requestItem{
				colIdx:  ci,
				reqIdx:  ri,
				col:     c.Name,
				request: r,
			})
		}
	}
	m.list.SetItems(items)
}

func (m *sidebar) selected() (requestItem, bool) {
	it, ok := m.list.SelectedItem().(requestItem)
	return it, ok
}

func (m *sidebar) update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return cmd
}

func (m *sidebar) view(focused bool) string {
	pane := m.st.paneBlurred
	if focused {
		pane = m.st.paneFocused
	}
	return pane.Width(m.width).Height(m.height).Render(m.list.View())
}
