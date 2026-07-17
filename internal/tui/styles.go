package tui

import (
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/lipgloss"
)

type styles struct {
	app         lipgloss.Style
	paneFocused lipgloss.Style
	paneBlurred lipgloss.Style
	title       lipgloss.Style
	header      lipgloss.Style
	headerKey   lipgloss.Style
	tabActive   lipgloss.Style
	tabInactive lipgloss.Style
	method      lipgloss.Style
	statusBar   lipgloss.Style
	statusOK    lipgloss.Style
	statusWarn  lipgloss.Style
	statusErr   lipgloss.Style
	scrollInfo  lipgloss.Style
	help        lipgloss.Style
	modal       lipgloss.Style
	selected    lipgloss.Style
	dim         lipgloss.Style
}

const (
	colorAccent lipgloss.Color = "12"
	colorMuted  lipgloss.Color = "240"
	colorGood   lipgloss.Color = "10"
	colorWarn   lipgloss.Color = "14"
	colorBad    lipgloss.Color = "9"
	colorBg     lipgloss.Color = "236"
	colorFg     lipgloss.Color = "15"
)

// methodColor maps an HTTP verb to a distinct ANSI color so requests are
// scannable at a glance, mirroring the convention used by API clients.
func methodColor(method string) lipgloss.Color {
	switch method {
	case "GET":
		return lipgloss.Color("2")
	case "POST":
		return lipgloss.Color("4")
	case "PUT", "PATCH":
		return lipgloss.Color("3")
	case "DELETE":
		return lipgloss.Color("1")
	default:
		return lipgloss.Color("6")
	}
}

// newHelpModel builds the help bar with brighter colors than the bubbles
// defaults, which are too dark to read on most dark terminals.
func newHelpModel() help.Model {
	h := help.New()
	keys := lipgloss.NewStyle().Foreground(colorAccent)
	desc := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	sep := lipgloss.NewStyle().Foreground(colorMuted)
	h.Styles.ShortKey = keys
	h.Styles.ShortDesc = desc
	h.Styles.ShortSeparator = sep
	h.Styles.Ellipsis = sep
	h.Styles.FullKey = keys
	h.Styles.FullDesc = desc
	h.Styles.FullSeparator = sep
	return h
}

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
		title:     base.Bold(true).Foreground(colorAccent),
		header:    base.Bold(true).Foreground(colorFg).Background(colorBg).Padding(0, 1),
		headerKey: base.Foreground(colorAccent).Background(colorBg),
		tabActive: base.
			Bold(true).
			Foreground(colorFg).
			Background(colorAccent).
			Padding(0, 1),
		tabInactive: base.Foreground(colorMuted).Padding(0, 1),
		method:      base.Bold(true).Foreground(colorFg).Background(colorGood).Padding(0, 1),
		statusBar:   base.Foreground(lipgloss.Color("250")).Background(colorBg).Padding(0, 1),
		statusOK:    base.Bold(true).Foreground(colorGood),
		statusWarn:  base.Bold(true).Foreground(colorWarn),
		statusErr:   base.Bold(true).Foreground(colorBad),
		scrollInfo:  base.Foreground(colorMuted),
		help:        base.Foreground(colorMuted),
		modal: base.
			Border(lipgloss.DoubleBorder()).
			BorderForeground(colorAccent).
			Padding(1, 2),
		selected: base.Bold(true).Foreground(colorFg).Background(colorAccent),
		dim:      base.Foreground(colorMuted),
	}
}
