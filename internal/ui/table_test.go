package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func TestTableHeaderBandRowRulesAndNumericAlign(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	applyTheme(themes[0])

	md := strings.Join([]string{
		"| Service | Latency | Notes |",
		"| --- | --- | --- |",
		"| auth | 12.4ms | ok |",
		"| billing | 148.0ms |  |",
	}, "\n")
	out := (&renderer{cwd: "/tmp"}).markdown(md, 80)
	plain := ansi.Strip(out)
	if !strings.Contains(plain, "┣") || !strings.Contains(plain, "━") || !strings.Contains(plain, "┫") {
		t.Fatalf("expected strong header divider in table:\n%s", plain)
	}
	// Short single-line table (<=8 rows) should stay compact without inner row rules.
	if strings.Contains(plain, "├") {
		t.Fatalf("short single-line table should not have row separators:\n%s", plain)
	}
	// Empty cell should render consistently as an em-dash placeholder.
	if !strings.Contains(plain, "—") {
		t.Fatalf("expected em-dash placeholder for empty cell:\n%s", plain)
	}
	// Auto-detected numeric column "Latency" should right-align "12.4ms" with "148.0ms".
	var row1, row2 string
	for _, l := range strings.Split(plain, "\n") {
		if strings.Contains(l, "12.4ms") {
			row1 = l
		}
		if strings.Contains(l, "148.0ms") {
			row2 = l
		}
	}
	end1 := strings.Index(row1, "12.4ms") + len("12.4ms")
	end2 := strings.Index(row2, "148.0ms") + len("148.0ms")
	if end1 != end2 {
		t.Fatalf("numeric column not right-aligned:\n%q\n%q", row1, row2)
	}
}

func TestTableNarrowAndManyColumnsFallback(t *testing.T) {
	headers := []string{"Name", "Owner", "Latency", "Status"}
	aligns := []int{0, 0, 2, 0}
	rows := [][]string{
		{"auth-api", "ทีมระบบ", "12.4ms", "ok"},
		{"billing", "中文团队", "148.0ms", ""},
	}
	// Narrow terminal (<70 cols) falls back to stacked key-value rows.
	narrow := renderTable(headers, aligns, rows, 50, false)
	plainNarrow := ansi.Strip(narrow)
	if strings.Contains(plainNarrow, "╭") {
		t.Fatalf("narrow table should fall back to stacked rows:\n%s", plainNarrow)
	}
	for _, want := range []string{"── 1", "── 2", "Name", "auth-api", "Latency", "12.4ms", "—"} {
		if !strings.Contains(plainNarrow, want) {
			t.Fatalf("narrow table missing %q:\n%s", want, plainNarrow)
		}
	}
	for i, l := range strings.Split(narrow, "\n") {
		if w := ansi.StringWidth(l); w > 50 {
			t.Fatalf("narrow table line %d overflowed 50 (got %d): %q", i, w, ansi.Strip(l))
		}
	}

	// More than 5 columns also falls back to stacked key-value rows.
	wideCols := []string{"C1", "C2", "C3", "C4", "C5", "C6"}
	wideAlign := make([]int, 6)
	wideRows := [][]string{{"a", "b", "c", "d", "e", "f"}}
	stacked := ansi.Strip(renderTable(wideCols, wideAlign, wideRows, 100, false))
	if strings.Contains(stacked, "╭") || !strings.Contains(stacked, "C6") {
		t.Fatalf("6-column table should use stacked fallback:\n%s", stacked)
	}
}

func TestTableFoldingClickAndCtrlO(t *testing.T) {
	t.Setenv("TEVEUS_CONFIG", t.TempDir())
	var sb strings.Builder
	sb.WriteString("| # | File | Lines |\n| ---: | --- | ---: |\n")
	for i := 1; i <= 16; i++ {
		fmt.Fprintf(&sb, "| %d | file_%02d.go | %d |\n", i, i, i*10)
	}
	m := New(Config{Dark: true})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 48})
	b := &block{kind: kindAssistant, text: sb.String()}
	m.add(b)
	m.refresh()

	collapsed := ansi.Strip(m.View())
	if !b.hasFold {
		t.Fatal("expected assistant block to mark hasFold=true for 16-row table")
	}
	if !strings.Contains(collapsed, "… +4 more rows · click / ctrl+o to expand") {
		t.Fatalf("expected folding footer in collapsed table:\n%s", collapsed)
	}
	if strings.Contains(collapsed, "file_16.go") {
		t.Fatalf("row 16 should be folded by default:\n%s", collapsed)
	}

	// Clicking the table expands this block.
	x, y := find(t, m, "file_01.go")
	mouse(m, tea.MouseActionPress, tea.MouseButtonLeft, x, y)
	mouse(m, tea.MouseActionRelease, tea.MouseButtonLeft, x, y)
	if !b.open {
		t.Fatal("clicking folded table block did not expand it")
	}
	expanded := ansi.Strip(m.View())
	if !strings.Contains(expanded, "file_16.go") {
		t.Fatalf("row 16 missing after clicking to expand:\n%s", expanded)
	}

	// Global ctrl+o toggles expand and clears per-block override cleanly.
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
	if !m.r.expand || b.open {
		t.Fatalf("ctrl+o did not enable global expand cleanly: expand=%v open=%v", m.r.expand, b.open)
	}
	if !strings.Contains(ansi.Strip(m.View()), "file_16.go") {
		t.Fatal("row 16 missing under global expand")
	}
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
	if m.r.expand || !strings.Contains(ansi.Strip(m.View()), "+4 more rows") {
		t.Fatal("second ctrl+o did not collapse table")
	}
}

func TestCopyTableProducesReadablePipeTable(t *testing.T) {
	t.Setenv("TEVEUS_CONFIG", t.TempDir())
	md := strings.Join([]string{
		"| Service | Owner | Notes |",
		"| --- | --- | --- |",
		"| auth-api | ทีมระบบ | กำลังทำงานปกติ |",
		"| billing | 中文团队 | a very long wrapped cell description for copy testing 🎉 |",
	}, "\n")
	m := New(Config{Dark: true})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
	m.add(&block{kind: kindAssistant, text: md})
	m.refresh()
	m.vp.GotoTop()

	m.sel.has, m.sel.anchor, m.sel.head = true, point{0, 0}, point{len(m.lines) - 1, 200}
	got := m.selectedText()
	for _, bad := range []string{"╭", "╮", "┣", "╋", "┫", "├", "┼", "┤", "╰", "┴", "╯", "│", "━"} {
		if strings.Contains(got, bad) {
			t.Fatalf("copied table still contains box-drawing char %q:\n%s", bad, got)
		}
	}
	for _, want := range []string{
		"| Service | Owner | Notes |",
		"| --- | --- | --- |",
		"auth-api",
		"ทีมระบบ",
		"中文团队",
		"🎉",
		"copy testing",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("copied table missing %q:\n%s", want, got)
		}
	}

	// Non-table lines containing pipes must be preserved untouched.
	pipeLines := []string{"echo foo | grep bar", "if a || b {"}
	cleaned := cleanCopiedTable(pipeLines)
	if strings.Join(cleaned, "\n") != strings.Join(pipeLines, "\n") {
		t.Fatalf("cleanCopiedTable modified non-table lines: %v", cleaned)
	}
}

func TestUnifiedShellOutputAndNoDoubleCodeBar(t *testing.T) {
	t.Setenv("TEVEUS_CONFIG", t.TempDir())
	m := New(Config{Dark: true})
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 30})

	m.handleShell(shellResultMsg{cmd: "go test ./...", out: "ok  pkg/a\nok  pkg/b", dur: 2100 * time.Millisecond})
	m.handleShell(shellResultMsg{cmd: "false", out: "boom", err: fmt.Errorf("exit status 1"), dur: 400 * time.Millisecond})
	m.add(&block{kind: kindCmdOut, text: "**Hooks**\n\n```json\n{\"ok\": true}\n```"})
	m.refresh()

	view := ansi.Strip(m.View())
	for _, want := range []string{
		"▸ OP 01  Shell  go test ./...  [OK] 2.1s",
		"│ ok  pkg/a",
		"▸ OP 02  Shell  false  [ERR] 0.4s",
		"│ exit status 1",
		"│ boom",
	} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q in unified command output view:\n%s", want, view)
		}
	}
	if strings.Contains(view, "│ ▎") {
		t.Fatalf("kindCmdOut code block should not render double left bar:\n%s", view)
	}
}
