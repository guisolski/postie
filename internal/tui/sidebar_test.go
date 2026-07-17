package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/gsolski/postie/internal/model"
)

func demoCollections() []*model.Collection {
	a := model.NewCollection("Alpha")
	r1 := model.NewRequest()
	r1.Name = "list users"
	r2 := model.NewRequest()
	r2.Name = "get user"
	a.Requests = append(a.Requests, r1, r2)
	b := model.NewCollection("Beta")
	return []*model.Collection{a, b}
}

func TestSidebarTreeRows(t *testing.T) {
	sb := resizeSidebar(newSidebar(newStyles()), 34, 20)
	sb = setCollections(sb, demoCollections())
	if len(sb.rows) != 4 {
		t.Fatalf("want 4 rows (2 headers + 2 requests), got %d", len(sb.rows))
	}
	if sb.rows[0].kind != rowCollection || sb.rows[3].kind != rowCollection {
		t.Fatal("headers not in expected positions")
	}
}

func TestSidebarCollapsePersistsAcrossRebuild(t *testing.T) {
	sb := resizeSidebar(newSidebar(newStyles()), 34, 20)
	cols := demoCollections()
	sb = setCollections(sb, cols)
	sb = toggleSelected(sb)
	if len(sb.rows) != 2 {
		t.Fatalf("collapse did not hide requests: %d rows", len(sb.rows))
	}
	sb = setCollections(sb, cols)
	if len(sb.rows) != 2 {
		t.Fatalf("collapsed state lost on rebuild: %d rows", len(sb.rows))
	}
	sb = toggleSelected(sb)
	if len(sb.rows) != 4 {
		t.Fatalf("expand did not restore requests: %d rows", len(sb.rows))
	}
}

func TestSidebarEnterTogglesHeaderAndLoadsRequest(t *testing.T) {
	m := New(nil, nil)
	out, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = out.(Model)
	out, _ = m.Update(dataLoadedMsg{collections: demoCollections()})
	m = out.(Model)
	m.zone = zoneSidebar

	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = out.(Model)
	if len(m.sidebar.rows) != 2 {
		t.Fatal("enter on header did not collapse the collection")
	}
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = out.(Model)

	m.sidebar.cursor = 1
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = out.(Model)
	if m.zone != zoneURL {
		t.Fatalf("enter on request did not load it (zone=%d)", m.zone)
	}
	if m.curCol != 0 || m.curReq != 0 {
		t.Fatalf("loaded indices wrong: col=%d req=%d", m.curCol, m.curReq)
	}
}

func TestDeleteAdjustsLoadedIndices(t *testing.T) {
	m := New(nil, nil)
	out, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = out.(Model)
	cols := demoCollections()
	out, _ = m.Update(dataLoadedMsg{collections: cols})
	m = out.(Model)

	m.curCol, m.curReq = 0, 1
	m.current = cols[0].Requests[1]
	m, _ = applyDeleteRequest(m, 0, 0)
	if m.curReq != 0 {
		t.Fatalf("delete above loaded request must decrement curReq, got %d", m.curReq)
	}

	m, _ = applyDeleteRequest(m, 0, 0)
	if m.curCol != -1 || m.curReq != -1 {
		t.Fatalf("deleting the loaded request must reset indices, got col=%d req=%d", m.curCol, m.curReq)
	}
}

func TestZoomToggle(t *testing.T) {
	m := New(nil, nil)
	out, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = out.(Model)
	m.zone = zoneResponse

	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("z")})
	m = out.(Model)
	if !m.zoomResp {
		t.Fatal("z did not zoom the response pane")
	}
	if strings.Contains(m.View(), "Collections") {
		t.Fatal("zoomed view still renders the sidebar")
	}
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = out.(Model)
	if m.zoomResp {
		t.Fatal("tab did not exit zoom")
	}
}

func TestNewCollectionRejectsDuplicate(t *testing.T) {
	cols := demoCollections()
	if !hasCollection(cols, " alpha ") {
		t.Fatal("duplicate detection must be case-insensitive and trimmed")
	}
	if hasCollection(cols, "Gamma") {
		t.Fatal("fresh name flagged as duplicate")
	}
}
