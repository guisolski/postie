package tui

import (
	"fmt"
	"strings"

	"github.com/atotto/clipboard"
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
		st       styles
		area     textarea.Model
		err      error
		fromClip bool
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
	modalConfirm
	modalPrompt
)

func newCurlModal(st styles) curlModal {
	a := textarea.New()
	a.Placeholder = "Paste a curl command here, then press Ctrl+S to import…"
	a.ShowLineNumbers = false
	a.SetWidth(70)
	a.SetHeight(8)
	a.Focus()
	cm := curlModal{st: st, area: a}
	if text := clipboardCurl(); text != "" {
		cm.area.SetValue(text)
		cm.fromClip = true
	}
	return cm
}

// clipboardCurl returns the system clipboard contents when they look like a
// curl command, so the import modal can prefill itself and the user only has
// to confirm with Ctrl+S.
func clipboardCurl() string {
	text, err := clipboard.ReadAll()
	if err != nil {
		return ""
	}
	text = strings.TrimSpace(text)
	if !strings.HasPrefix(text, "curl ") {
		return ""
	}
	return text
}

func updateCurlModal(cm curlModal, msg tea.Msg) (curlModal, tea.Cmd, *model.Request, bool) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "esc":
			return cm, nil, nil, true
		case "ctrl+s":
			req, err := curl.Parse(cm.area.Value())
			if err != nil {
				cm.err = err
				return cm, nil, nil, false
			}
			return cm, nil, req, true
		}
	}
	var cmd tea.Cmd
	cm.area, cmd = cm.area.Update(msg)
	return cm, cmd, nil, false
}

func (cm curlModal) view(width, height int) string {
	title := cm.st.title.Render("Import from curl")
	hint := cm.st.dim.Render("Ctrl+S import · Esc cancel")
	if cm.fromClip {
		hint = cm.st.statusOK.Render("✓ curl pasted from clipboard") + cm.st.dim.Render("  ·  Ctrl+S import · Esc cancel")
	}
	body := []string{title, "", cm.area.View(), "", hint}
	if cm.err != nil {
		body = append(body, cm.st.statusErr.Render(cm.err.Error()))
	}
	box := cm.st.modal.Render(lipgloss.JoinVertical(lipgloss.Left, body...))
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

func (em envModal) rows() int { return len(em.envs) + 1 }

func updateEnvModal(em envModal, msg tea.Msg) (envModal, tea.Cmd, envAction) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return em, nil, envAction{}
	}

	switch {
	case em.naming:
		return updateEnvNaming(em, km)
	case em.editing:
		return updateEnvEditing(em, km)
	default:
		return updateEnvList(em, km)
	}
}

func updateEnvList(em envModal, km tea.KeyMsg) (envModal, tea.Cmd, envAction) {
	switch km.String() {
	case "esc":
		return em, nil, envAction{close: true}
	case "up", "k":
		if em.cursor > 0 {
			em.cursor--
		}
	case "down", "j":
		if em.cursor < em.rows()-1 {
			em.cursor++
		}
	case "enter":
		return em, nil, envAction{close: true, activateSet: true, activeIdx: em.cursor - 1}
	case "e":
		if em.cursor > 0 {
			em = startEnvEditing(em)
		}
	case "n":
		em.naming = true
		return em, em.name.Focus(), envAction{}
	}
	return em, nil, envAction{}
}

func startEnvEditing(em envModal) envModal {
	env := em.envs[em.cursor-1]
	em.vars.SetValue(varsToText(env.Vars))
	em.editing = true
	em.vars.Focus()
	return em
}

func updateEnvEditing(em envModal, km tea.KeyMsg) (envModal, tea.Cmd, envAction) {
	switch km.String() {
	case "esc":
		em.editing = false
		em.vars.Blur()
		return em, nil, envAction{}
	case "ctrl+s":
		env := em.envs[em.cursor-1]
		env.Vars = textToVars(em.vars.Value())
		em.editing = false
		em.vars.Blur()
		return em, nil, envAction{changed: true}
	}
	var cmd tea.Cmd
	em.vars, cmd = em.vars.Update(km)
	return em, cmd, envAction{}
}

func updateEnvNaming(em envModal, km tea.KeyMsg) (envModal, tea.Cmd, envAction) {
	switch km.String() {
	case "esc":
		em.naming = false
		em.name.Blur()
		em.name.SetValue("")
		return em, nil, envAction{}
	case "enter":
		name := strings.TrimSpace(em.name.Value())
		if name != "" {
			em.envs = append(em.envs, model.NewEnvironment(name))
			em.cursor = len(em.envs)
		}
		em.naming = false
		em.name.Blur()
		em.name.SetValue("")
		return em, nil, envAction{changed: true}
	}
	var cmd tea.Cmd
	em.name, cmd = em.name.Update(km)
	return em, cmd, envAction{}
}

func (em envModal) view(width, height int) string {
	var lines []string
	lines = append(lines, em.st.title.Render("Environments"))
	lines = append(lines, "")

	lines = append(lines, em.row(0, "None", em.active == -1))
	for i, e := range em.envs {
		label := fmt.Sprintf("%s  (%d vars)", e.Name, len(e.Vars))
		lines = append(lines, em.row(i+1, label, em.active == i))
	}
	lines = append(lines, "")

	switch {
	case em.naming:
		lines = append(lines, em.st.dim.Render("New environment:"), em.name.View())
	case em.editing:
		lines = append(lines,
			em.st.dim.Render("Edit vars (key=value per line) · Ctrl+S save · Esc back"),
			em.vars.View())
	default:
		lines = append(lines, em.st.dim.Render("↑↓ move · Enter activate · e edit · n new · Esc close"))
	}

	box := em.st.modal.Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, box)
}

func (em envModal) row(idx int, label string, active bool) string {
	marker := "  "
	if active {
		marker = em.st.statusOK.Render("● ")
	}
	if idx == em.cursor {
		return em.st.selected.Render("▸ " + marker + label)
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
