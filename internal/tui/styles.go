package tui

import "github.com/charmbracelet/lipgloss"

type styles struct {
	app         lipgloss.Style
	paneFocused lipgloss.Style
	paneBlurred lipgloss.Style
	title       lipgloss.Style
	tabActive   lipgloss.Style
	tabInactive lipgloss.Style
	method      lipgloss.Style
	statusBar   lipgloss.Style
	statusOK    lipgloss.Style
	statusErr   lipgloss.Style
	help        lipgloss.Style
	modal       lipgloss.Style
	selected    lipgloss.Style
	dim         lipgloss.Style
}

var (
	colorAccent = lipgloss.Color("12")
	colorMuted  = lipgloss.Color("240")
	colorGood   = lipgloss.Color("10")
	colorBad    = lipgloss.Color("9")
	colorBg     = lipgloss.Color("236")
)

func newStyles() styles {
	base := lipgloss.NewStyle()
	return styles{
		app: base,
		paneFocused: base.
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorAccent),
		paneBlurred: base.
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorMuted),
		title: base.Bold(true).Foreground(colorAccent),
		tabActive: base.
			Bold(true).
			Foreground(lipgloss.Color("15")).
			Background(colorAccent).
			Padding(0, 1),
		tabInactive: base.Foreground(colorMuted).Padding(0, 1),
		method:      base.Bold(true).Foreground(lipgloss.Color("15")).Background(colorGood).Padding(0, 1),
		statusBar:   base.Foreground(lipgloss.Color("250")).Background(colorBg).Padding(0, 1),
		statusOK:    base.Bold(true).Foreground(colorGood),
		statusErr:   base.Bold(true).Foreground(colorBad),
		help:        base.Foreground(colorMuted),
		modal: base.
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorAccent).
			Padding(1, 2),
		selected: base.Bold(true).Foreground(lipgloss.Color("15")).Background(colorAccent),
		dim:      base.Foreground(colorMuted),
	}
}
