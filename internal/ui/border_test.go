package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// With the Left Index Rail, joinSideLines pads/truncates every rail row to
// exact m.sideW so Thai SARA AM, emoji and failed-tool tags in the ledger
// never shift or tear the │ border on column m.sideW-1.
func TestBorderStaysOnItsColumn(t *testing.T) {
	t.Setenv("TEVEUS_CONFIG", t.TempDir())
	m := New(Config{Dark: true})
	m.settings.ShowSide = true
	m.Update(tea.WindowSizeMsg{Width: 160, Height: 45})
	m.add(&block{kind: kindUser, text: "ทำ playbook ใหม่ ⚠ ทดสอบคำสั่งและสำรวจ"})
	m.add(&block{kind: kindAssistant, text: "## สิ่งที่ควรทำ\n\n| สิ่งที่สร้าง | ค่า |\n|---|---|\n| user | logstash UID 984 ⚠ |\n\nเนื้อความยาว ๆ ที่ต้อง wrap หลายบรรทัด ทำ คำ สำ"})
	m.add(&block{kind: kindTool, name: "Bash", input: map[string]any{"command": "ls bin 2>/dev/null | head; find /opt/homebrew/bin /usr/local/bin ~/.local/bin -maxdepth 1 -name tool"}, result: "exit code 1", state: toolFailed})
	m.refresh()
	lines := strings.Split(m.View(), "\n")
	ruleRow := m.mastheadHeight() - 1
	col := m.sideW - 1
	for i := ruleRow; i < len(lines); i++ {
		want := "│"
		if i == ruleRow {
			want = "┬"
		}
		if got := ansi.Strip(ansi.Cut(lines[i], col, col+1)); got != want {
			t.Errorf("row %d: rail divider is %q, want %q", i, got, want)
		}
	}
}

// A row a cell short of its column must be padded, not joined as it is.
func TestJoinSidesPadsShortRows(t *testing.T) {
	got := joinSides("abc  \ndef", "|x|\n|y|", 6)
	for i, l := range strings.Split(got, "\n") {
		if w := ansi.StringWidth(l); w != 9 {
			t.Errorf("row %d is %d cells: %q", i, w, l)
		}
	}
}
