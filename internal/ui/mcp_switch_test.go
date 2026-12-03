package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/stawan15/teveus/internal/agent"
)

// Every server is a row with an on/off switch, and clicking it flips that
// server rather than opening a submenu.
func TestMCPListHasSwitches(t *testing.T) {
	m := New(Config{Dark: true})
	cs := m.mcpChoices(nil, []agent.MCPServerStatus{
		{Name: "pastel", Scope: "user", State: "connected", Tools: []string{"a", "b"},
			Target: "https://x/api/mcp"},
		{Name: "playwright", Scope: "user", State: "connected", Tools: make([]string, 25),
			Target: "npx -y playwright"},
	})
	var rows []string
	for _, c := range cs {
		if strings.Contains(c.label, "pastel") || strings.Contains(c.label, "playwright") {
			rows = append(rows, c.label+" — "+c.desc)
		}
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %v", rows)
	}
	if !strings.Contains(rows[0], "pastel") || !strings.Contains(rows[0], "2 tools") {
		t.Errorf("row 0 = %q", rows[0])
	}
	if !strings.Contains(rows[1], "25 tools") {
		t.Errorf("row 1 = %q", rows[1])
	}
}

// A disabled server says so, and keeps its count for when it comes back.
func TestMCPDisabledRow(t *testing.T) {
	m := New(Config{Dark: true})
	cs := m.mcpChoices(nil, []agent.MCPServerStatus{
		{Name: "pastel", State: "off", Disabled: true, Tools: []string{"a", "b"}},
	})
	if !strings.Contains(cs[0].desc, "off") || !strings.Contains(cs[0].desc, "2 tools when on") {
		t.Errorf("desc = %q", cs[0].desc)
	}
	// And it offers no sign-in or token prompt while off.
	for _, c := range cs[1:] {
		if strings.Contains(c.label, "Sign in") || strings.Contains(c.label, "Add a token") {
			t.Errorf("offered %q for a disabled server", c.label)
		}
	}
}

// Space flips the selected server and leaves the list open, so a run of
// servers can be switched without coming back to /mcp for each one. The row
// keeps a stable value so the cursor can be put back on it afterwards.
func TestMCPSpaceSwitchesInPlace(t *testing.T) {
	m := New(Config{Dark: true})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	switched := 0
	m.pop = popup{mode: popPicker, title: "MCP servers", mcp: true, flat: true, all: []choice{
		{label: "● pastel", value: "mcp:pastel",
			toggle: func(*Model) tea.Cmd { switched++; return nil }},
		{label: "Add a server"},
	}}
	m.pop.list = m.pop.all

	if _, cmd := m.handlePopupKey(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}); switched != 1 || cmd != nil {
		t.Fatalf("space did not switch: switched=%d", switched)
	}
	if m.pop.mode != popPicker || m.pop.title != "MCP servers" {
		t.Errorf("space closed the list: %+v", m.pop)
	}
	if m.pop.query != "" {
		t.Errorf("space typed into the search: %q", m.pop.query)
	}

	// On a row with nothing to switch, space stays inert and never reaches
	// the input box behind the picker.
	m.pop.move(1)
	m.handlePopupKey(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
	if switched != 1 || m.pop.query != "" || m.input.Value() != "" {
		t.Errorf("space on a plain row: switched=%d query=%q input=%q", switched, m.pop.query, m.input.Value())
	}
}

// The picker puts the cursor back on the server it was left on, so a second
// space flips the same one again instead of jumping to the top.
func TestMCPPickerKeepsCursorOnServer(t *testing.T) {
	t.Setenv("TEVEUS_CONFIG", t.TempDir())
	// The list itself only needs the status rows; a nil engine is fine here
	// because nothing is connected or switched.
	m := New(Config{Dark: true})
	st := []agent.MCPServerStatus{
		{Name: "a", State: "connected", Tools: []string{"x"}},
		{Name: "b", State: "off", Disabled: true},
		{Name: "c", State: "connected"},
	}
	m.pop = popup{mode: popPicker, mcp: true, all: m.mcpChoices(nil, st)}
	m.pop.filter()
	m.pop.sel = 1
	if c, ok := m.pop.current(); !ok || c.value != "mcp:b" {
		t.Fatalf("row 1 = %+v", c)
	}
}
