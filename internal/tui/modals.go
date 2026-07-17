package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/gsolski/postie/internal/curl"
	"github.com/gsolski/postie/internal/model"
)

type (
	modalKind int

	curlModal struct {
		st   styles
		area textarea.Model
		err  error
	}

	envAction struct {
		close       bool
		activateSet bool
		activeIdx   int
		changed     bool
	}

	envModal struct {
		st      styles
		envs    []*model.Environment
		cursor  int
		active  int
		editing bool
		naming  bool
		vars    textarea.Model
		name    textinput.Model
	}
)

const (
	modalNone modalKind = iota
	modalCurl
	modalEnv
)

func newCurlModal(st styles) curlModal {
	a := textarea.New()
	a.Placeholder = "Paste a curl command here, then press Ctrl+S to import…"
	a.ShowLineNumbers = false
	a.SetWidth(70)
	a.SetHeight(8)
	a.Focus()
	return curlModal{st: st, area: a}
}

func (m *curlModal) update(msg tea.Msg) (tea.Cmd, *model.Request, bool) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "esc":
			return nil, nil, true
		case "ctrl+s":
			req, err := curl.Parse(m.area.Value())
			if err != nil {
				m.err = err
				return nil, nil, false
			}
			return nil, req, true
		}
	}
	var cmd tea.Cmd
	m.area, cmd = m.area.Update(msg)
	return cmd, nil, false
}

func (m *curlModal) view(width, height int) string {
	title := m.st.title.Render("Import from curl")
	hint := m.st.dim.Render("Ctrl+S import · Esc cancel")
	body := []string{title, "", m.area.View(), "", hint}
	if m.err != nil {
		body = append(body, m.st.statusErr.Render(m.err.Error()))
	}
	box := m.st.modal.Render(lipgloss.JoinVertical(lipgloss.Left, body...))
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}

func newEnvModal(st styles, envs []*model.Environment, active int) envModal {
	vars := textarea.New()
	vars.ShowLineNumbers = false
	vars.SetWidth(60)
	vars.SetHeight(8)

	name := textinput.New()
	name.Placeholder = "environment name"

	return envModal{
		st:     st,
		envs:   envs,
		active: active,
		cursor: active + 1,
		vars:   vars,
		name:   name,
	}
}

func (m *envModal) rows() int { return len(m.envs) + 1 }

func (m *envModal) update(msg tea.Msg) (tea.Cmd, envAction) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return nil, envAction{}
	}

	switch {
	case m.naming:
		return m.updateNaming(km)
	case m.editing:
		return m.updateEditing(km)
	default:
		return m.updateList(km)
	}
}

func (m *envModal) updateList(km tea.KeyMsg) (tea.Cmd, envAction) {
	switch km.String() {
	case "esc", "f3":
		return nil, envAction{close: true}
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < m.rows()-1 {
			m.cursor++
		}
	case "enter":
		return nil, envAction{close: true, activateSet: true, activeIdx: m.cursor - 1}
	case "e":
		if m.cursor > 0 {
			m.startEditing()
		}
	case "n":
		m.naming = true
		return m.name.Focus(), envAction{}
	}
	return nil, envAction{}
}

func (m *envModal) startEditing() {
	env := m.envs[m.cursor-1]
	m.vars.SetValue(varsToText(env.Vars))
	m.editing = true
	m.vars.Focus()
}

func (m *envModal) updateEditing(km tea.KeyMsg) (tea.Cmd, envAction) {
	switch km.String() {
	case "esc":
		m.editing = false
		m.vars.Blur()
		return nil, envAction{}
	case "ctrl+s":
		env := m.envs[m.cursor-1]
		env.Vars = textToVars(m.vars.Value())
		m.editing = false
		m.vars.Blur()
		return nil, envAction{changed: true}
	}
	var cmd tea.Cmd
	m.vars, cmd = m.vars.Update(km)
	return cmd, envAction{}
}

func (m *envModal) updateNaming(km tea.KeyMsg) (tea.Cmd, envAction) {
	switch km.String() {
	case "esc":
		m.naming = false
		m.name.Blur()
		m.name.SetValue("")
		return nil, envAction{}
	case "enter":
		name := strings.TrimSpace(m.name.Value())
		if name != "" {
			m.envs = append(m.envs, model.NewEnvironment(name))
			m.cursor = len(m.envs)
		}
		m.naming = false
		m.name.Blur()
		m.name.SetValue("")
		return nil, envAction{changed: true}
	}
	var cmd tea.Cmd
	m.name, cmd = m.name.Update(km)
	return cmd, envAction{}
}

func (m *envModal) view(width, height int) string {
	var lines []string
	lines = append(lines, m.st.title.Render("Environments"))
	lines = append(lines, "")

	lines = append(lines, m.row(0, "None", m.active == -1))
	for i, e := range m.envs {
		label := fmt.Sprintf("%s  (%d vars)", e.Name, len(e.Vars))
		lines = append(lines, m.row(i+1, label, m.active == i))
	}
	lines = append(lines, "")

	switch {
	case m.naming:
		lines = append(lines, m.st.dim.Render("New environment:"), m.name.View())
	case m.editing:
		lines = append(lines,
			m.st.dim.Render("Edit vars (key=value per line) · Ctrl+S save · Esc back"),
			m.vars.View())
	default:
		lines = append(lines, m.st.dim.Render("↑↓ move · Enter activate · e edit · n new · Esc close"))
	}

	box := m.st.modal.Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}

func (m *envModal) row(idx int, label string, active bool) string {
	marker := "  "
	if active {
		marker = m.st.statusOK.Render("● ")
	}
	if idx == m.cursor {
		return m.st.selected.Render("▸ " + marker + label)
	}
	return "  " + marker + label
}

func varsToText(vars map[string]string) string {
	var b strings.Builder
	for k, v := range vars {
		fmt.Fprintf(&b, "%s=%s\n", k, v)
	}
	return strings.TrimRight(b.String(), "\n")
}

func textToVars(text string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out
}
