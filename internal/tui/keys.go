package tui

import "github.com/charmbracelet/bubbles/key"

type (
	keyMap struct {
		NextZone      key.Binding
		PrevZone      key.Binding
		Send          key.Binding
		Save          key.Binding
		ImportCurl    key.Binding
		Env           key.Binding
		NewRequest    key.Binding
		SidebarLoad   key.Binding
		SidebarToggle key.Binding
		SidebarHide   key.Binding
		SidebarDelete key.Binding
		SidebarRename key.Binding
		SidebarNewCol key.Binding
		MethodCycle   key.Binding
		EditorType    key.Binding
		RespTab       key.Binding
		RespSearch    key.Binding
		RespFilter    key.Binding
		RespCopy      key.Binding
		RespRaw       key.Binding
		RespZoom      key.Binding
		Help          key.Binding
		Quit          key.Binding
	}

	// helpKeys adapts a per-zone binding set to the bubbles help.KeyMap
	// interface so the bottom bar can show only the shortcuts that work
	// in the focused pane.
	helpKeys struct {
		short []key.Binding
		full  [][]key.Binding
	}
)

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
			key.WithKeys("ctrl+r"),
			key.WithHelp("ctrl+r", "send"),
		),
		Save: key.NewBinding(
			key.WithKeys("ctrl+s"),
			key.WithHelp("ctrl+s", "save"),
		),
		NewRequest: key.NewBinding(
			key.WithKeys("ctrl+n"),
			key.WithHelp("ctrl+n", "new request"),
		),
		ImportCurl: key.NewBinding(
			key.WithKeys("ctrl+o"),
			key.WithHelp("ctrl+o", "import curl"),
		),
		Env: key.NewBinding(
			key.WithKeys("ctrl+e"),
			key.WithHelp("ctrl+e", "environment"),
		),
		SidebarLoad: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "load"),
		),
		SidebarToggle: key.NewBinding(
			key.WithKeys(" "),
			key.WithHelp("space", "expand/collapse"),
		),
		SidebarHide: key.NewBinding(
			key.WithKeys("ctrl+b"),
			key.WithHelp("ctrl+b", "toggle collections"),
		),
		SidebarDelete: key.NewBinding(
			key.WithKeys("d"),
			key.WithHelp("d", "delete"),
		),
		SidebarRename: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "rename"),
		),
		SidebarNewCol: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "new collection"),
		),
		MethodCycle: key.NewBinding(
			key.WithKeys("up", "down"),
			key.WithHelp("↑↓", "method"),
		),
		EditorType: key.NewBinding(
			key.WithKeys("ctrl+t"),
			key.WithHelp("ctrl+t", "body/auth type"),
		),
		RespTab: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "body/headers"),
		),
		RespSearch: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "search json"),
		),
		RespFilter: key.NewBinding(
			key.WithKeys(":"),
			key.WithHelp(":", "jq filter"),
		),
		RespCopy: key.NewBinding(
			key.WithKeys("y", "Y"),
			key.WithHelp("y/Y", "copy value/path"),
		),
		RespRaw: key.NewBinding(
			key.WithKeys("r"),
			key.WithHelp("r", "raw json"),
		),
		RespZoom: key.NewBinding(
			key.WithKeys("z"),
			key.WithHelp("z", "zoom"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "help"),
		),
		Quit: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "quit"),
		),
	}
}

func (h helpKeys) ShortHelp() []key.Binding { return h.short }

func (h helpKeys) FullHelp() [][]key.Binding { return h.full }

// zoneHelp picks the short-help bindings for the focused zone; the full
// reference behind ? always shows everything.
func zoneHelp(m Model) helpKeys {
	k := m.keys
	var short []key.Binding
	switch m.zone {
	case zoneSidebar:
		short = []key.Binding{
			k.SidebarLoad, k.SidebarToggle, k.SidebarDelete, k.SidebarRename,
			k.SidebarNewCol, k.SidebarHide, k.NewRequest, k.Send, k.Help,
		}
	case zoneMethod:
		short = []key.Binding{k.MethodCycle, k.NextZone, k.Send, k.Save, k.Help}
	case zoneBody, zoneAuth:
		short = []key.Binding{k.Send, k.Save, k.EditorType, k.NextZone, k.ImportCurl, k.Env}
	case zoneResponse:
		short = []key.Binding{
			k.RespTab, k.RespSearch, k.RespFilter, k.RespCopy, k.RespRaw,
			k.RespZoom, k.Help,
		}
	default:
		short = []key.Binding{k.Send, k.Save, k.NextZone, k.SidebarHide, k.ImportCurl, k.Env, k.Quit}
	}
	return helpKeys{short: short, full: k.FullHelp()}
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.NextZone, k.Send, k.Save, k.NewRequest, k.ImportCurl, k.Env, k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.NextZone, k.PrevZone, k.Quit},
		{k.Send, k.Save, k.NewRequest},
		{k.SidebarLoad, k.SidebarToggle, k.SidebarDelete},
		{k.SidebarRename, k.SidebarNewCol, k.SidebarHide},
		{k.RespTab, k.RespSearch, k.RespFilter},
		{k.RespCopy, k.RespRaw, k.RespZoom},
		{k.ImportCurl, k.Env, k.EditorType},
	}
}
