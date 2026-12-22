package ui

import (
	"encoding/json"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/stawan15/teveus/internal/agent"
	"github.com/stawan15/teveus/internal/claude"
)

// Whatever the transcript holds, every frame must be exactly as tall as the
// window and no line may be wider: one overflowing line makes the terminal
// wrap it, which shifts the whole screen (the Thai SARA AM bug).
func TestScreenNeverOverflows(t *testing.T) {
	t.Setenv("TEVEUS_CONFIG", t.TempDir())
	mixed := "ดูหน้าตาเว็บเขาทำง่ายๆเอง น้ำ กำลัง · 中文字符和全角标点，测试 · emoji 🎉👩‍💻🇹🇭 · é combining · ພາສາລາວຳ"
	long := "https://example.com/" + strings.Repeat("a-very-long-path-segment/", 20)
	// Thai and Chinese as people type them: no spaces, so a renderer that only
	// breaks at word boundaries has nowhere to break and draws past its column.
	unbroken := strings.Repeat("เช็คให้แล้วครับสามรายการนี้เป็นของคนละrepoกับteveusควรmergeไหม", 3)
	table := "| name | description | notes |\n|---|---|---|\n| " + strings.Repeat("wide cell ", 20) + " | ทำ | 中文 |\n"
	for _, size := range [][2]int{{40, 12}, {56, 18}, {70, 22}, {80, 24}, {100, 30}, {120, 36}, {160, 40}, {200, 45}} {
		w, h := size[0], size[1]
		m := New(Config{Dark: true})
		m.Update(tea.WindowSizeMsg{Width: w, Height: h})
		m.add(&block{kind: kindUser, text: unbroken})
		m.add(&block{kind: kindAssistant, text: unbroken})
		m.add(&block{kind: kindAssistant, text: "## " + unbroken})
		m.add(&block{kind: kindAssistant, text: unbroken, streaming: true})
		m.add(&block{kind: kindInfo, text: unbroken})
		m.add(&block{kind: kindError, text: unbroken})
		m.refresh()
		for _, l := range m.lines {
			if got := ansi.StringWidth(l); got > m.chatW {
				t.Fatalf("%dx%d: a transcript line is %d wide, chat column is %d", w, h, got, m.chatW)
			}
		}
		m.blocks, m.lines, m.blockStart, m.tc = nil, nil, nil, prefixCache{}
		m.Update(tea.WindowSizeMsg{Width: w, Height: h})
		m.add(&block{kind: kindUser, text: mixed + "\n" + long})
		m.add(&block{kind: kindAssistant, text: "## " + mixed + "\n\n" + table + "\n```go\n\tfunc x() { // " + mixed + "\n```\n" + long})
		m.add(&block{kind: kindTool, name: "Bash", input: map[string]any{"command": "echo " + mixed + " " + long},
			result: "\x1b[31mred\x1b[0m\t" + mixed + "\n" + long, state: toolDone})
		m.add(&block{kind: kindTool, name: "Edit", input: map[string]any{"file_path": "/x/" + mixed + ".go", "old_string": "a\t" + mixed, "new_string": "b\t" + long}, state: toolDone})
		m.add(&block{kind: kindInfo, text: mixed})
		m.add(&block{kind: kindError, text: long})
		m.add(&block{kind: kindTurnEnd, text: "Worked for 3s · " + mixed})
		m.add(&block{kind: kindAssistant, text: mixed, streaming: true})
		m.refresh()

		check := func(stage string) {
			t.Helper()
			view := m.View()
			if strings.ContainsAny(view, "ำຳ") {
				t.Fatalf("%dx%d %s: raw SARA AM reached the screen", w, h, stage)
			}
			lines := strings.Split(view, "\n")
			if len(lines) != h {
				t.Fatalf("%dx%d %s: %d lines, want %d", w, h, stage, len(lines), h)
			}
			for i, l := range lines {
				if got := ansi.StringWidth(l); got > w {
					t.Fatalf("%dx%d %s: line %d is %d wide: %q", w, h, stage, i, got, ansi.Strip(l))
				}
			}
		}
		check("transcript")

		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(mixed)})
		m.Update(newlineKey)
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(long)})
		check("multi-line input")

		in, _ := json.Marshal(map[string]any{"command": strings.Repeat(mixed+" ", 5), "description": mixed})
		m.handleEvent(&claude.PermissionRequest{RequestID: "p1", ToolName: "Bash", Input: in, Description: mixed,
			Suggestions: json.RawMessage(`["rule"]`), AlwaysLabel: "always allow `" + mixed + "` commands in this project"})
		m.layout()
		check("permission prompt")
		m.perms = nil
		m.layout()

		m.Update(tea.KeyMsg{Type: tea.KeyCtrlK})
		check("palette")
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})

		m.settings.Onboarded = true
		m.askClaudeNotice(func(*Model) tea.Cmd { return nil })
		check("Claude Code notice")
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})

		m.openEffortSlider()
		check("effort slider")
		m.Update(tea.KeyMsg{Type: tea.KeyEsc})

		m.pop = popup{mode: popReview, title: "Review rewind", hint: mixed, flat: true,
			all: []choice{{label: long + mixed, desc: strings.Repeat("changed ", 12), value: "x"}}}
		m.pop.filter()
		m.pop.body = m.rewindDiff(agent.RewindFile{
			Path: long, Status: agent.RewindModified,
			Before: []byte(strings.Repeat(mixed+"\n", 30)), After: []byte(strings.Repeat(long+"\n", 30)),
		}, w-6, max(3, min(10, h-16)))
		m.layout()
		check("rewind review")
		m.pop.close()
		m.layout()

		m.vp.GotoTop()
		m.sel.has, m.sel.anchor, m.sel.head = true, point{0, 0}, point{3, 10}
		check("selection")
	}
}

// TestFitWidthKeepsEveryLine guards the wrapper itself: a line that gets broken
// in two must not push the lines after it out of the result. Reusing the
// split slice's array for the output did exactly that, because one wrapped line
// appends more entries than it consumes.
func TestFitWidthKeepsEveryLine(t *testing.T) {
	long := strings.Repeat("A", 30)
	out := fitWidth("head\n"+long+"\nkeep me\nkeep me too", 10)
	for _, want := range []string{"head", "keep me", "keep me to", "o"} {
		if !strings.Contains(out, want) {
			t.Fatalf("fitWidth dropped %q:\n%s", want, out)
		}
	}
	for i, l := range strings.Split(out, "\n") {
		if got := ansi.StringWidth(l); got > 10 {
			t.Fatalf("line %d is %d wide: %q", i, got, l)
		}
	}
}
