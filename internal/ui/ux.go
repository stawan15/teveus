package ui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// openHelp lists every shortcut, searchable by typing.
func (m *Model) openHelp() {
	type row struct{ group, key, what string }
	rows := []row{
		{"Basics", "enter", "send your message"},
		{"Basics", "shift+enter", "new line in the message (or ctrl+j)"},
		{"Basics", "ctrl+v", "paste an image (or drop an image file)"},
		{"Basics", "↑ ↓", "previous messages"},
		{"Basics", "esc esc", "stop the current task"},
		{"Basics", "ctrl+c ctrl+c", "quit"},
		{"Find anything", "ctrl+k", "command palette: every action"},
		{"Find anything", "/", "slash commands (e.g. /q to quit)"},
		{"Find anything", "@", "attach a file by name"},
		{"Find anything", "?  or F1", "this help"},
		{"Work", "shift+tab", "permission mode: ask first → auto-edit → plan only → autopilot"},
		{"Work", "!command", "run a shell command, e.g. !npm test"},
		{"Work", "/undo", "undo the last turn's file changes"},
		{"Work", "/rewind", "review what changed, then restore files and conversation to an earlier turn"},
		{"Work", "/diff", "show what changed"},
		{"Work", "/resume", "reopen an earlier conversation"},
		{"Work", "/sessions", "run several conversations at once (alt+1…9 to switch; on macOS Terminal turn on Use Option as Meta Key)"},
		{"Work", "/model", "switch model"},
		{"Work", "/login", "connect an AI provider"},
		{"Read & copy", "drag", "select text; release to copy"},
		{"Read & copy", "double / triple click", "select a word / a line"},
		{"Read & copy", "ctrl+y", "copy the last reply"},
		{"Read & copy", "click a tool", "open or close its output"},
		{"Read & copy", "ctrl+o", "open or close all tool output"},
		{"Read & copy", "wheel / shift+↑ ↓ / pgup pgdn", "scroll the conversation"},
		{"Look & feel", "/settings", "all preferences"},
		{"Look & feel", "/theme", "colours (incl. high contrast)"},
		{"Look & feel", "ctrl+b", "show or hide the sidebar"},
	}
	var cs []choice
	for _, r := range rows {
		cs = append(cs, choice{group: r.group, label: r.key, desc: r.what})
	}
	m.openPicker("Keyboard & commands  ·  type to search", cs, 0)
}

// openSettings shows every preference with its current value; toggles apply
// immediately and the list reopens on the same row.
func (m *Model) openSettings() { m.openSettingsAt(0) }

func (m *Model) openSettingsAt(sel int) {
	toggle := func(i int, f func(m *Model) tea.Cmd) func(m *Model) tea.Cmd {
		return func(m *Model) tea.Cmd {
			cmd := f(m)
			m.openSettingsAt(i)
			return cmd
		}
	}
	items := []struct {
		group, label, value string
		run                 func(m *Model) tea.Cmd
	}{
		{"Experience", "Theme", theme.Name, func(m *Model) tea.Cmd { m.openThemePicker(); return nil }},
		{"Layout", "Sidebar", onOff(!m.settings.HideSide), func(m *Model) tea.Cmd { return m.toggleSidebar() }},
		{"Layout", "Tool output expanded", onOff(m.r.expand), func(m *Model) tea.Cmd { return m.toggleDetails() }},
		{"Layout", "Mouse (scroll, select, click)", onOff(!m.settings.NoMouse), func(m *Model) tea.Cmd { return m.toggleMouse() }},
		{"AI", "Model", orDefault(shortModel(m.model)), func(m *Model) tea.Cmd { m.openModelPicker(); return nil }},
		{"AI", "Reasoning effort", m.effort(), func(m *Model) tea.Cmd { m.openEffortSlider(); return nil }},
		{"Setup", "Connect providers…", "", func(m *Model) tea.Cmd { return m.openLogin("") }},
		{"Setup", "Check for updates", onOff(!m.settings.NoUpdateCheck), func(m *Model) tea.Cmd { return m.toggleUpdateCheck() }},
	}
	var cs []choice
	for i, it := range items {
		run := it.run
		switch it.label {
		case "Sidebar", "Tool output expanded", "Mouse (scroll, select, click)", "Check for updates":
			run = toggle(i, run) // on/off rows stay in the list so you can see the change
		}
		c := choice{group: it.group, label: it.label, key: it.value, run: run}
		if it.value == "on" {
			c.badge = "on"
			c.key = ""
		}
		cs = append(cs, c)
	}
	m.openPicker("Settings", cs, sel)
}

func orDefault(s string) string {
	if s == "" {
		return "default"
	}
	return s
}
