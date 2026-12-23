package ui

import (
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func press(m *Model, s string) {
	switch s {
	case "enter":
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	case "down":
		m.Update(tea.KeyMsg{Type: tea.KeyDown})
	case "esc":
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	default:
		for _, r := range s {
			m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		}
	}
}

func TestHelpAndSettings(t *testing.T) {
	t.Setenv("TEVEUS_CONFIG", t.TempDir())
	m := New(Config{Dark: true})
	m.Update(tea.WindowSizeMsg{Width: 160, Height: 34})
	if os.Getenv("SNAP") != "" {
		t.Log("welcome:\n" + plain(m.View()))
	}
	press(m, "?")
	if m.pop.mode != popPicker || !strings.Contains(m.pop.title, "Keyboard") {
		t.Fatalf("? did not open help: %q", m.pop.title)
	}
	press(m, "undo")
	if c, _ := m.pop.current(); c.label != "/undo" {
		t.Fatalf("help search found %q", c.label)
	}
	press(m, "esc")

	press(m, "/settings")
	press(m, "enter")
	if m.pop.title != "Settings" {
		t.Fatalf("settings title %q", m.pop.title)
	}
	if os.Getenv("SNAP") != "" {
		t.Log("settings:\n" + plain(m.View()))
	}
	// toggle "Sidebar" (2nd row) and stay in the list
	press(m, "down")
	press(m, "enter")
	if !m.settings.HideSide || m.pop.title != "Settings" || m.pop.sel != 1 {
		t.Fatalf("hideSidebar=%v title=%q sel=%d", m.settings.HideSide, m.pop.title, m.pop.sel)
	}
}

func TestNarrowWindowsDoNotOverflow(t *testing.T) {
	t.Setenv("TEVEUS_CONFIG", t.TempDir())
	for _, w := range []int{40, 50, 70} {
		m := New(Config{Dark: true})
		m.Update(tea.WindowSizeMsg{Width: w, Height: 20})
		for i, l := range strings.Split(m.View(), "\n") {
			if ansi.StringWidth(l) > w {
				t.Fatalf("width %d line %d overflows: %d %q", w, i, ansi.StringWidth(l), ansi.Strip(l))
			}
		}
	}
}
