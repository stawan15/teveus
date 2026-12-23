package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/stawan15/teveus/internal/backend"
)

func buildV3Model(t *testing.T, w, h int) *Model {
	t.Helper()
	t.Setenv("TEVEUS_CONFIG", t.TempDir())
	m := New(Config{Cwd: "/proj/teveus", Model: "deepseek-v4.1-flash", Version: "0.42.0", Dark: true, Settings: Settings{Effort: "high"}})
	m.engine, m.branch, m.sessionID = "api", "main", "s1abcd"
	m.context, m.contextMax = 84000, 200000
	m.tokIn, m.tokOut, m.tokCache = 1200, 180, 760
	m.Update(tea.WindowSizeMsg{Width: w, Height: h})

	now := time.Now()
	m.add(&block{kind: kindUser, text: "Check latency and fix the discount bug"})
	m.add(&block{kind: kindTool, name: "Bash", state: toolDone,
		input: map[string]any{"command": "go test ./..."}, result: "ok  pkg/a\nok  pkg/b",
		started: now.Add(-2100 * time.Millisecond), finished: now})
	m.add(&block{kind: kindTool, name: "Bash", state: toolFailed,
		input: map[string]any{"command": "go test ./ui"}, result: "Exit code 1\noverflow at 40 cols",
		started: now.Add(-800 * time.Millisecond), finished: now})
	m.add(&block{kind: kindAssistant, text: "Updated `cart.go` and recorded latencies:\n\n| Service | Latency | Status |\n| --- | ---: | --- |\n| auth | 12.4ms | ok |\n| billing | 148.0ms | warn |\n"})
	m.add(&block{kind: kindTurnEnd, text: "2.9s · 2 tools · 1.2k in / 180 out · 63% cached"})
	m.recordTouchedFile(m.blocks[1])
	m.refresh()
	m.vp.GotoTop()
	return m
}

// buildV3WideFixture models the primary 160x45 readability scenario from
// docs/design-v3.md: a long technical reply with headings, inline code, list,
// code block, tool output, and the slim 26-column rail beside a full-width
// reading column.
func buildV3WideFixture(t *testing.T) *Model {
	t.Helper()
	t.Setenv("TEVEUS_CONFIG", t.TempDir())
	m := New(Config{Cwd: "/proj/teveus", Model: "opencode/deepseek-v4.1-flash", Version: "0.42.0", Dark: true, Settings: Settings{Effort: "high"}})
	m.engine, m.branch, m.sessionID = "api", "main", "s3abcd"
	m.context, m.contextMax = 84000, 200000
	m.tokIn, m.tokOut, m.tokCache = 1200, 180, 760
	m.cost, m.lastTurnCost = 0.015, 0.015
	m.Update(tea.WindowSizeMsg{Width: 160, Height: 45})

	now := time.Now()
	m.add(&block{kind: kindUser, text: "Explain why discount calculation failed and summarize the patch"})
	m.add(&block{kind: kindTool, name: "Bash", state: toolDone,
		input: map[string]any{"command": "go test ./internal/pricing/..."}, result: "ok  internal/pricing  0.14s\nPASS",
		started: now.Add(-2100 * time.Millisecond), finished: now})
	editBlock := &block{kind: kindTool, name: "Edit", state: toolDone,
		input: map[string]any{
			"file_path":  "/proj/teveus/internal/pricing/cart.go",
			"old_string": "return sum * discount",
			"new_string": "return sum * (1 - discount)",
		},
		result:  "updated",
		started: now.Add(-600 * time.Millisecond), finished: now}
	m.add(editBlock)
	m.recordTouchedFile(editBlock)
	m.add(&block{kind: kindAssistant, text: "# Discount bug fix\n\n## Root cause\n\nIn `cart.go`, the helper `Total` returned the discount amount instead of the discounted total. See the [pricing spec](https://example.com/pricing) for rounding rules.\n\n- `discount` represents a fraction in `[0, 1]`.\n- Callers expect `sum * (1 - discount)` after clamping.\n- Existing unit tests checked only `discount = 0`.\n\n### Patch applied\n\n```go\n// Total applies a fractional discount to sum.\nfunc Total(items []float64, discount float64) float64 {\n\tsum := 0.0\n\tfor _, v := range items {\n\t\tsum += v\n\t}\n\treturn sum * (1 - discount)\n}\n```\n\n| Case | Before | After |\n| --- | ---: | ---: |\n| 100 @ 10% | 10.00 | 90.00 |\n| 50 @ 20% | 10.00 | 40.00 |\n"})
	m.add(&block{kind: kindTurnEnd, text: "2.7s · 2 tools · 1.2k in / 180 out · 63% cached · $0.015"})
	m.refresh()
	m.vp.GotoTop()
	return m
}

// TestDesignV3Snapshots verifies the Quiet Signal v3 screens at 160x45 (rail
// visible, full-width reading column) and tiling widths 120/88/60/40.
// Run UPDATE_SNAP=1 go test ./internal/ui -run TestDesignV3Snapshots to refresh.
func TestDesignV3Snapshots(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	applyTheme(themes[0])
	defer applyTheme(themes[0])

	update := os.Getenv("UPDATE_SNAP") == "1"
	snapDir := filepath.Join("testdata", "design-v3")

	checkSnap := func(t *testing.T, key string, w, h int, out string) {
		t.Helper()
		plainOut := trimSnapshotText(ansi.Strip(out))
		rows := strings.Split(out, "\n")
		if len(rows) != h {
			t.Fatalf("%s: got %d rows, want %d", key, len(rows), h)
		}
		for i, r := range rows {
			if rw := ansi.StringWidth(r); rw > w {
				t.Fatalf("%s row %d overflowed width %d (got %d): %q", key, i, w, rw, ansi.Strip(r))
			}
		}
		p := filepath.Join(snapDir, key+".txt")
		if update {
			if err := os.MkdirAll(snapDir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(plainOut+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			return
		}
		want, err := os.ReadFile(p)
		if err != nil {
			if os.IsNotExist(err) {
				t.Fatalf("missing golden snapshot %s (run UPDATE_SNAP=1 go test ./internal/ui -run TestDesignV3Snapshots)", p)
			}
			t.Fatal(err)
		}
		if plainOut != trimSnapshotText(string(want)) {
			t.Fatalf("v3 snapshot mismatch for %s:\n--- got ---\n%s\n--- want ---\n%s", key, plainOut, string(want))
		}
	}

	t.Run("responsive_rail_and_two_modes", func(t *testing.T) {
		t.Setenv("TEVEUS_CONFIG", t.TempDir())
		m := New(Config{Dark: true})
		for _, tc := range []struct {
			w    int
			side bool
		}{{40, false}, {80, false}, {120, false}, {139, false}, {140, true}, {160, true}, {200, true}, {260, true}} {
			m.Update(tea.WindowSizeMsg{Width: tc.w, Height: 45})
			if got := m.sideW > 0; got != tc.side {
				t.Fatalf("width %d: rail visible = %v, want %v", tc.w, got, tc.side)
			}
			lp, cw := m.contentGeom()
			pane := tc.w - m.sideW
			wantPad := 2
			if pane < 60 {
				wantPad = 1
			}
			if pane < 24 {
				wantPad = 0
			}
			if lp != wantPad || cw != max(pane-wantPad*2, 1) {
				t.Fatalf("width %d: contentGeom = (%d,%d), want (%d,%d)", tc.w, lp, cw, wantPad, max(pane-wantPad*2, 1))
			}
		}
		// The breakpoint is responsive in both directions and ctrl+b hides it.
		m.Update(tea.WindowSizeMsg{Width: 200, Height: 45})
		m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		if m.sideW != 0 || m.chatW != 100 {
			t.Fatalf("resize to 100: sideW=%d chatW=%d, want 0 and 100", m.sideW, m.chatW)
		}
		m.Update(tea.WindowSizeMsg{Width: 200, Height: 45})
		if m.sideW != sidebarWidth {
			t.Fatalf("resize back to 200: sideW=%d, want %d", m.sideW, sidebarWidth)
		}
		m.toggleSidebar()
		if m.sideW != 0 || !m.settings.HideSide {
			t.Fatalf("toggle hide at 200: sideW=%d hide=%v", m.sideW, m.settings.HideSide)
		}
		m.settings.HideSide = false
		m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		before := m.settings.HideSide
		m.toggleSidebar()
		if m.settings.HideSide != before {
			t.Fatal("toggle on a narrow window should explain the breakpoint, not flip it")
		}
		if m.mode != "auto" {
			t.Fatalf("default mode = %q, want auto", m.mode)
		}
		for _, legacy := range []string{"", "default", "acceptEdits", "bypassPermissions", "dontAsk"} {
			if got := normalizeMode(legacy); got != "auto" {
				t.Fatalf("normalizeMode(%q) = %q, want auto", legacy, got)
			}
		}
		if got := normalizeMode("plan"); got != "plan" {
			t.Fatalf("normalizeMode(plan) = %q, want plan", got)
		}
	})

	t.Run("reading_160", func(t *testing.T) {
		m := buildV3WideFixture(t)
		out := m.View()
		plain := ansi.Strip(out)
		for _, forbidden := range []string{"[S1", "[API]", "[AUTOPILOT]", "[01]", "[OK]", "[ERR]", "[RUN]", "[TABLE", "◆ 01 AI", "OP 01", "INDEX", "ACTIVITY", "▚", "❯", "▌", "▸", "◇", "↳", "▰", "▱", "✓", "✗", "↑", "↓"} {
			if strings.Contains(plain, forbidden) {
				t.Errorf("160x45 fixture still contains v2 chrome %q", forbidden)
			}
		}
		if !strings.Contains(plain, "deepseek-v4.1-flash") {
			t.Errorf("160x45 fixture clipped model name:\n%s", plain)
		}
		if strings.Count(plain, "deepseek-v4.1-flash") < 2 || !strings.Contains(plain, "opencode/") {
			t.Errorf("expected unclipped model name in both header and 26-col rail:\n%s", plain)
		}
		if !strings.Contains(plain, "Root cause") || strings.Contains(plain, "ROOT CAUSE") {
			t.Errorf("expected sentence-case H2 heading 'Root cause':\n%s", plain)
		}
		checkSnap(t, "reading_160", 160, 45, out)
	})

	for _, size := range [][2]int{{120, 34}, {88, 30}, {60, 22}, {40, 16}} {
		w, h := size[0], size[1]
		cases := map[string]func() string{
			"quiet": func() string {
				return buildV3Model(t, w, h).View()
			},
			"welcome": func() string {
				t.Setenv("TEVEUS_CONFIG", t.TempDir())
				m := New(Config{Cwd: "/proj/teveus", Version: "0.42.0", Dark: true})
				m.engine, m.branch = "", "main"
				m.Update(tea.WindowSizeMsg{Width: w, Height: h})
				m.refresh()
				return m.View()
			},
			"palette": func() string {
				m := buildV3Model(t, w, h)
				m.openPalette()
				return m.View()
			},
			"approval": func() string {
				m := buildV3Model(t, w, h)
				in, _ := json.Marshal(map[string]any{"command": "go test ./..."})
				m.handleEvent(&backend.PermissionRequest{RequestID: "p1", ToolName: "Bash", Input: in, Description: "run tests"})
				m.layout()
				return m.View()
			},
		}
		for name, render := range cases {
			key := fmt.Sprintf("%s_%03d", name, w)
			t.Run(key, func(t *testing.T) {
				checkSnap(t, key, w, h, render())
			})
		}
	}
}

// TestCopyStripsQuietSignalChrome verifies selecting across user turns,
// tools, markdown, tables, and turn receipts produces clean pasteable text.
func TestComposerPlaceholderVisibleUnderTrueColor(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	for _, w := range []int{40, 60, 120} {
		m := buildV3Model(t, w, 30)
		if m.input.Width() < 20 {
			t.Fatalf("width %d: textarea width = %d, want readable input", w, m.input.Width())
		}
		if plain := ansi.Strip(m.View()); !strings.Contains(plain, "type a request") {
			t.Fatalf("width %d: composer placeholder clipped:\n%s", w, plain)
		}
	}
}

func TestCopyStripsQuietSignalChrome(t *testing.T) {
	m := buildV3Model(t, 100, 32)
	m.sel.has, m.sel.anchor, m.sel.head = true, point{0, 0}, point{len(m.lines) - 1, 200}
	got := m.selectedText()
	for _, chrome := range []string{"ok 2.1s", "failed 0.8s", "ok  2.9s", "╭", "╰"} {
		if strings.Contains(got, chrome) {
			t.Fatalf("copied text still contains chrome %q:\n%s", chrome, got)
		}
	}
	for _, want := range []string{
		"Check latency and fix the discount bug",
		"ok  pkg/a",
		"Updated cart.go and recorded latencies:",
		"| Service | Latency | Status |",
		"| auth | 12.4ms | ok |",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("copied text missing %q:\n%s", want, got)
		}
	}
}

func TestCopyStripsQuietSignalChromeAtNarrowWidth(t *testing.T) {
	m := buildV3Model(t, 60, 40)
	m.sel.has, m.sel.anchor, m.sel.head = true, point{0, 0}, point{len(m.lines) - 1, 200}
	got := m.selectedText()
	for _, chrome := range []string{"ok  2.9s", "failed 0.8s"} {
		if strings.Contains(got, chrome) {
			t.Fatalf("narrow copied text still contains chrome %q:\n%s", chrome, got)
		}
	}
	if !strings.Contains(got, "Check latency and fix the discount bug") {
		t.Fatalf("narrow copied text missing prose:\n%s", got)
	}
}

func TestCopyStripsQuietSignalChromeAtWideCenteredWidth(t *testing.T) {
	m := buildV3WideFixture(t)
	m.sel.has, m.sel.anchor, m.sel.head = true, point{0, 0}, point{len(m.lines) - 1, 200}
	got := m.selectedText()
	for _, chrome := range []string{"ok 2.1s", "ok 0.6s", "ok  2.7s", "▌", "▎"} {
		if strings.Contains(got, chrome) {
			t.Fatalf("wide copied text still contains chrome %q:\n%s", chrome, got)
		}
	}
	if !strings.Contains(got, "Explain why discount calculation failed") ||
		!strings.Contains(got, "return sum * (1 - discount)") ||
		!strings.Contains(got, "| 100 @ 10% | 10.00 | 90.00 |") {
		t.Fatalf("wide copied text missing expected content:\n%s", got)
	}
}

func TestCopyStripsQuietSignalChromeManyTools(t *testing.T) {
	m := buildV3Model(t, 100, 40)
	now := time.Now()
	for i := 0; i < 105; i++ {
		m.add(&block{kind: kindTool, name: "Bash", state: toolDone,
			input: map[string]any{"command": fmt.Sprintf("echo %d", i)}, result: "ok",
			started: now.Add(-time.Second), finished: now})
	}
	m.refresh()
	m.vp.GotoTop()
	m.sel.has, m.sel.anchor, m.sel.head = true, point{0, 0}, point{len(m.lines) - 1, 200}
	got := m.selectedText()
	for _, chrome := range []string{"ok 1.0s", "failed", "running"} {
		if strings.Contains(got, chrome) {
			t.Fatalf("many-tool copied text still contains chrome %q", chrome)
		}
	}
}
