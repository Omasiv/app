package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/omasiv/app/desktop/updates"
)

// The menu bar's own items. Each one runs a command the page has registered (ui/commands), by id,
// so a menu item and its shortcut and its palette entry are one thing. The page tells us which
// commands are available right now ("menu-enabled"), and the items for the rest grey out.
const (
	eventMenuCommand = "menu-command"
	eventMenuEnabled = "menu-enabled"
)

type menuItem struct {
	command string // the registered command's id
	label   string
	accel   string // Wails accelerator, shown in the menu; empty for none
}

// menuSection is one top-level menu. Role items (undo, copy, quit, full screen) stay native.
type menuSection struct {
	label string
	items [][]menuItem // groups, drawn with a separator between them
}

var appMenuSections = []menuSection{
	{label: "File", items: [][]menuItem{
		{
			{"entry.new", "New Entry", "CmdOrCtrl+N"},
		},
		{
			{"library.capture.note", "New Note", "CmdOrCtrl+Shift+N"},
			{"library.capture.scratchpad", "Write to Scratchpad", "CmdOrCtrl+Shift+J"},
			{"library.new-map", "New Map", ""},
		},
		{
			{"save", "Save Draft", "CmdOrCtrl+S"},
			{"sync", "Sync Now", "CmdOrCtrl+Shift+S"},
			{"push-held", "Push Changes…", ""},
		},
	}},
	{label: "Go", items: [][]menuItem{
		{
			{"go-home", "Sites", "CmdOrCtrl+Shift+H"},
			{"library.go.library", "Library", "CmdOrCtrl+Shift+Y"},
			{"library.go.notes", "Notes", "CmdOrCtrl+Shift+O"},
			{"library.go.scratchpad", "Scratchpad", "CmdOrCtrl+Shift+U"},
		},
		{
			{"back", "Back", "CmdOrCtrl+["},
			{"forward", "Forward", "CmdOrCtrl+]"},
		},
		{
			{"palette.open", "Search or Run a Command…", "CmdOrCtrl+K"},
		},
	}},
}

// viewItems sit at the top of the View menu, above the native zoom and full screen roles.
var viewItems = []menuItem{
	{"toggle-sidebar", "Show or Hide Sidebar", "CmdOrCtrl+\\"},
	{"focus", "Focus Mode", "CmdOrCtrl+Shift+F"},
}

// buildMenu makes the application menu and returns the items by command id, to enable or disable.
func buildMenu(emit func(command string)) (*application.Menu, map[string]*application.MenuItem) {
	menu := application.NewMenu()
	byCommand := map[string]*application.MenuItem{}
	add := func(m *application.Menu, it menuItem) {
		mi := m.Add(it.label)
		if it.accel != "" {
			mi.SetAccelerator(it.accel)
		}
		command := it.command
		mi.OnClick(func(*application.Context) { emit(command) })
		byCommand[command] = mi
	}

	menu.AddRole(application.AppMenu)
	for i, s := range appMenuSections {
		sub := menu.AddSubmenu(s.label)
		for g, group := range s.items {
			if g > 0 {
				sub.AddSeparator()
			}
			for _, it := range group {
				add(sub, it)
			}
		}
		if i == 0 {
			sub.AddSeparator()
			sub.AddRole(application.CloseWindow)
		}
		if s.label == "File" {
			// Edit sits right after File, as on every Mac app.
			menu.AddRole(application.EditMenu)
		}
	}
	view := menu.AddSubmenu("View")
	for _, it := range viewItems {
		add(view, it)
	}
	view.AddSeparator()
	view.AddRole(application.ToggleFullscreen)
	view.AddSeparator()
	view.AddRole(application.ZoomIn)
	view.AddRole(application.ZoomOut)
	view.AddRole(application.ResetZoom)
	menu.AddRole(application.WindowMenu)
	menu.AddRole(application.HelpMenu)
	return menu, byCommand
}

// addUpdateMenu adds "Check for Updates…" and the "Update Channel" submenu to a menu made by
// buildMenu. On macOS they go in the app menu right under About: the role submenu cannot take an
// item at an index, so its About item is removed and the head is rebuilt (About, then the update
// items), which leaves the rest of the menu in place. Elsewhere the app menu does not exist, so
// they go at the end of the Help menu. A nil u (a development build) adds nothing.
func addUpdateMenu(menu *application.Menu, u *updates.Service, emit func(command string)) {
	if u == nil || u.Status().Phase == updates.PhaseDisabled {
		return
	}
	if appItem := menu.FindByRole(application.AppMenu); appItem != nil {
		appMenu := appItem.GetSubmenu()
		if about := appMenu.FindByRole(application.About); about != nil {
			head := application.NewMenu()
			head.AddRole(application.About)
			head.AddSeparator()
			addUpdateItems(head, u, emit)
			appMenu.RemoveMenuItem(about)
			appMenu.Prepend(head)
			return
		}
	}
	if help := menu.FindByRole(application.HelpMenu); help != nil {
		sub := help.GetSubmenu()
		sub.AddSeparator()
		addUpdateItems(sub, u, emit)
	}
}

// addUpdateItems adds the update check and the channel radios to m. The check runs as the page's
// "check-updates" command, so the page can say what it found.
func addUpdateItems(m *application.Menu, u *updates.Service, emit func(command string)) {
	m.Add("Check for Updates…").OnClick(func(*application.Context) {
		emit("check-updates")
	})
	channels := m.AddSubmenu("Update Channel")
	stable := channels.AddRadio("Stable", true)
	beta := channels.AddRadio("Beta", true)
	showChannel := func() {
		ch := u.Status().Channel
		stable.SetChecked(ch == updates.ChannelStable)
		beta.SetChecked(ch == updates.ChannelBeta)
	}
	pick := func(c updates.Channel) func(*application.Context) {
		return func(*application.Context) {
			if err := u.SetChannel(string(c)); err != nil {
				log.Printf("update channel: %v", err)
			}
			showChannel()
		}
	}
	stable.OnClick(pick(updates.ChannelStable))
	beta.OnClick(pick(updates.ChannelBeta))
	showChannel()
}
