package tui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	NextZone   key.Binding
	PrevZone   key.Binding
	Send       key.Binding
	Save       key.Binding
	ImportCurl key.Binding
	Env        key.Binding
	NewRequest key.Binding
	Help       key.Binding
	Quit       key.Binding
}

func defaultKeyMap() keyMap {
	return keyMap{
		NextZone: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "next pane"),
		),
		PrevZone: key.NewBinding(
			key.WithKeys("shift+tab"),
			key.WithHelp("shift+tab", "prev pane"),
		),
		Send: key.NewBinding(
			key.WithKeys("f5", "ctrl+g"),
			key.WithHelp("f5", "send"),
		),
		Save: key.NewBinding(
			key.WithKeys("ctrl+s"),
			key.WithHelp("ctrl+s", "save"),
		),
		ImportCurl: key.NewBinding(
			key.WithKeys("f2"),
			key.WithHelp("f2", "import curl"),
		),
		Env: key.NewBinding(
			key.WithKeys("f3"),
			key.WithHelp("f3", "environment"),
		),
		NewRequest: key.NewBinding(
			key.WithKeys("f4"),
			key.WithHelp("f4", "new request"),
		),
		Help: key.NewBinding(
			key.WithKeys("f1"),
			key.WithHelp("f1", "help"),
		),
		Quit: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "quit"),
		),
	}
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.NextZone, k.Send, k.Save, k.ImportCurl, k.Env, k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.NextZone, k.PrevZone, k.NewRequest},
		{k.Send, k.Save, k.ImportCurl, k.Env},
		{k.Help, k.Quit},
	}
}
