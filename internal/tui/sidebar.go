package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/gsolski/postie/internal/model"
)

type (
	sidebarRowKind int

	sidebarRow struct {
		kind    sidebarRowKind
		colIdx  int
		reqIdx  int
		col     string
		request *model.Request
	}

	sidebar struct {
		st        styles
		cols      []*model.Collection
		rows      []sidebarRow
		collapsed map[string]bool
		cursor    int
		offset    int
		width     int
		height    int
	}
)

const (
	rowCollection sidebarRowKind = iota
	rowRequest
)

func newSidebar(st styles) sidebar {
	return sidebar{st: st, collapsed: map[string]bool{}}
}

func resizeSidebar(sb sidebar, w, h int) sidebar {
	sb.width = w
	sb.height = h
	return clampSidebar(sb)
}

func setCollections(sb sidebar, cols []*model.Collection) sidebar {
	var prev *sidebarRow
	if sb.cursor >= 0 && sb.cursor < len(sb.rows) {
		row := sb.rows[sb.cursor]
		prev = &row
	}
	sb.cols = cols
	sb.rows = rebuildRows(sb.collapsed, cols)
	sb.cursor = locateRow(sb.rows, prev)
	return clampSidebar(sb)
}

func rebuildRows(collapsed map[string]bool, cols []*model.Collection) []sidebarRow {
	n := len(cols)
	for _, c := range cols {
		n += len(c.Requests)
	}
	rows := make([]sidebarRow, 0, n)
	for ci, c := range cols {
		rows = append(rows, sidebarRow{kind: rowCollection, colIdx: ci, reqIdx: -1, col: c.Name})
		if collapsed[c.Name] {
			continue
		}
		for ri, r := range c.Requests {
			rows = append(rows, sidebarRow{
				kind:    rowRequest,
				colIdx:  ci,
				reqIdx:  ri,
				col:     c.Name,
				request: r,
			})
		}
	}
	return rows
}

// locateRow keeps the cursor on the same logical row across rebuilds,
// falling back to the row's collection header when the row is gone.
func locateRow(rows []sidebarRow, prev *sidebarRow) int {
	if prev == nil {
		return 0
	}
	headerIdx := 0
	for i, r := range rows {
		if r.kind == prev.kind && r.col == prev.col && r.reqIdx == prev.reqIdx {
			return i
		}
		if r.kind == rowCollection && r.col == prev.col {
			headerIdx = i
		}
	}
	return headerIdx
}

func (sb sidebar) selected() (sidebarRow, bool) {
	if sb.cursor < 0 || sb.cursor >= len(sb.rows) {
		return sidebarRow{}, false
	}
	return sb.rows[sb.cursor], true
}

func toggleSelected(sb sidebar) sidebar {
	row, ok := sb.selected()
	if !ok || row.kind != rowCollection {
		return sb
	}
	sb.collapsed[row.col] = !sb.collapsed[row.col]
	sb.rows = rebuildRows(sb.collapsed, sb.cols)
	sb.cursor = locateRow(sb.rows, &row)
	return clampSidebar(sb)
}

func focusCollection(sb sidebar, name string) sidebar {
	for i, r := range sb.rows {
		if r.kind == rowCollection && r.col == name {
			sb.cursor = i
			break
		}
	}
	return clampSidebar(sb)
}

func updateSidebar(sb sidebar, msg tea.Msg) (sidebar, tea.Cmd) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return sb, nil
	}
	switch km.String() {
	case "up", "k":
		sb.cursor--
	case "down", "j":
		sb.cursor++
	case "g":
		sb.cursor = 0
	case "G":
		sb.cursor = len(sb.rows) - 1
	case " ":
		sb = toggleSelected(sb)
	case "right", "l":
		if row, sel := sb.selected(); sel && row.kind == rowCollection && sb.collapsed[row.col] {
			sb = toggleSelected(sb)
		}
	case "left", "h":
		row, sel := sb.selected()
		if !sel {
			break
		}
		if row.kind == rowCollection {
			if !sb.collapsed[row.col] {
				sb = toggleSelected(sb)
			}
		} else {
			sb.cursor = locateRow(sb.rows, &sidebarRow{kind: rowCollection, colIdx: row.colIdx, reqIdx: -1, col: row.col})
		}
	}
	return clampSidebar(sb), nil
}

func clampSidebar(sb sidebar) sidebar {
	if len(sb.rows) == 0 {
		sb.cursor, sb.offset = 0, 0
		return sb
	}
	if sb.cursor < 0 {
		sb.cursor = 0
	}
	if sb.cursor >= len(sb.rows) {
		sb.cursor = len(sb.rows) - 1
	}
	vis := max(sb.visibleRows(), 1)
	if sb.cursor < sb.offset {
		sb.offset = sb.cursor
	}
	if sb.cursor >= sb.offset+vis {
		sb.offset = sb.cursor - vis + 1
	}
	if sb.offset < 0 {
		sb.offset = 0
	}
	return sb
}

// visibleRows is the row budget inside the pane: borders (2) plus the
// title line and the blank line under it.
func (sb sidebar) visibleRows() int {
	return sb.height - 4
}

func (sb sidebar) view(focused bool) string {
	pane := sb.st.paneBlurred
	if focused {
		pane = sb.st.paneFocused
	}
	lines := make([]string, 0, sb.visibleRows()+2)
	lines = append(lines, sb.st.title.Render("Collections"), "")
	if len(sb.rows) == 0 {
		lines = append(lines,
			sb.st.dim.Render("No collections"),
			sb.st.dim.Render("c new collection"),
			sb.st.dim.Render("ctrl+n new request"),
		)
	} else {
		end := min(sb.offset+max(sb.visibleRows(), 1), len(sb.rows))
		for i := sb.offset; i < end; i++ {
			lines = append(lines, sb.renderRow(i))
		}
	}
	content := lipgloss.JoinVertical(lipgloss.Left, lines...)
	return pane.Width(sb.width).Height(sb.height).Render(content)
}

func (sb sidebar) renderRow(i int) string {
	row := sb.rows[i]
	budget := max(sb.width-12, 8)
	if row.kind == rowCollection {
		arrow := "▾"
		if sb.collapsed[row.col] {
			arrow = "▸"
		}
		count := 0
		if row.colIdx >= 0 && row.colIdx < len(sb.cols) {
			count = len(sb.cols[row.colIdx].Requests)
		}
		plain := fmt.Sprintf("%s %s (%d)", arrow, truncateName(row.col, budget), count)
		if i == sb.cursor {
			return sb.st.selected.Render("▸ " + plain)
		}
		return sb.st.title.Render(plain)
	}
	name := truncateName(requestName(row.request), budget)
	if i == sb.cursor {
		return sb.st.selected.Render(fmt.Sprintf("▸   %-6s %s", row.request.Method, name))
	}
	method := lipgloss.NewStyle().Bold(true).
		Foreground(methodColor(row.request.Method)).
		Render(fmt.Sprintf("%-6s", row.request.Method))
	return "  " + method + " " + name
}

func requestName(r *model.Request) string {
	if r == nil || r.Name == "" {
		return "untitled"
	}
	return r.Name
}

func truncateName(s string, budget int) string {
	runes := []rune(s)
	if len(runes) <= budget {
		return s
	}
	if budget <= 1 {
		return "…"
	}
	return string(runes[:budget-1]) + "…"
}
