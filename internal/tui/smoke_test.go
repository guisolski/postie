package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/gsolski/postie/internal/model"
)

func TestReducerThreadsState(t *testing.T) {
	m := New(nil, nil)

	out, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = out.(Model)
	if m.width != 120 || m.height != 40 {
		t.Fatalf("window size not persisted: w=%d h=%d", m.width, m.height)
	}

	view := m.View()
	for _, want := range []string{"postie", "Response"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view missing %q:\n%s", want, view)
		}
	}

	start := m.zone
	out, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = out.(Model)
	if m.zone == start {
		t.Fatalf("tab did not advance zone (still %d)", m.zone)
	}

	out, _ = m.Update(dataLoadedMsg{collections: []*model.Collection{model.NewCollection("Demo")}})
	m = out.(Model)
	if len(m.collections) != 1 || m.collections[0].Name != "Demo" {
		t.Fatalf("dataLoadedMsg not persisted: %+v", m.collections)
	}
}

func TestEditorRoundTrip(t *testing.T) {
	ed := newReqEditor(newStyles())
	req := model.NewRequest()
	req.Method = "POST"
	req.URL = "https://example.com/{{id}}"

	ed = loadEditor(ed, req)
	got := ed.toRequest("rt")
	if got.Method != "POST" || got.URL != "https://example.com/{{id}}" {
		t.Fatalf("editor round-trip lost data: %+v", got)
	}
}
