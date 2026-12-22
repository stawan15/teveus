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

func buildV2LedgerModel(t *testing.T, w, h int) *Model {
	t.Helper()
	t.Setenv("TEVEUS_CONFIG", t.TempDir())
	m := New(Config{Cwd: "/proj/teveus", Model: "gpt-5.4", Version: "0.41.0", Dark: true, Settings: Settings{Effort: "high"}})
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

// TestDesignV2Snapshots verifies the Signal Ledger v2 screens across 120, 88,
// 60, and 40 columns and checks/updates golden files in testdata/design-v2/.
// Run UPDATE_SNAP=1 go test ./internal/ui -run TestDesignV2Snapshots to refresh.
func TestDesignV2Snapshots(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	applyTheme(themes[0])
	defer applyTheme(themes[0])

	update := os.Getenv("UPDATE_SNAP") == "1"
	snapDir := filepath.Join("testdata", "design-v2")

	for _, size := range [][2]int{{120, 34}, {88, 30}, {60, 22}, {40, 16}} {
		w, h := size[0], size[1]
		cases := map[string]func() string{
			"ledger": func() string {
				return buildV2LedgerModel(t, w, h).View()
			},
			"welcome": func() string {
				t.Setenv("TEVEUS_CONFIG", t.TempDir())
				m := New(Config{Cwd: "/proj/teveus", Version: "0.41.0", Dark: true})
				m.engine, m.branch = "", "main"
				m.Update(tea.WindowSizeMsg{Width: w, Height: h})
				m.refresh()
				return m.View()
			},
			"palette": func() string {
				m := buildV2LedgerModel(t, w, h)
				m.openPalette()
				return m.View()
			},
			"approval": func() string {
				m := buildV2LedgerModel(t, w, h)
				in, _ := json.Marshal(map[string]any{"command": "go test ./..."})
				m.handleEvent(&backend.PermissionRequest{RequestID: "p1", ToolName: "Bash", Input: in, Description: "run tests"})
				m.layout()
				return m.View()
			},
		}
		for name, render := range cases {
			key := name + "_" + string(rune('0'+w/100)) + string(rune('0'+(w/10)%10)) + string(rune('0'+w%10))
			t.Run(key, func(t *testing.T) {
				out := render()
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
						t.Fatalf("missing golden snapshot %s (run UPDATE_SNAP=1 go test ./internal/ui -run TestDesignV2Snapshots)", p)
					}
					t.Fatal(err)
				}
				if plainOut != trimSnapshotText(string(want)) {
					t.Fatalf("v2 snapshot mismatch for %s:\n--- got ---\n%s\n--- want ---\n%s", key, plainOut, string(want))
				}
			})
		}
	}
}

// TestCopyStripsSignalLedgerChrome verifies selecting across user turns,
// numbered ops, assistant spine, and datasheets produces clean pasteable text.
func TestCopyStripsSignalLedgerChrome(t *testing.T) {
	m := buildV2LedgerModel(t, 100, 32)
	m.sel.has, m.sel.anchor, m.sel.head = true, point{0, 0}, point{len(m.lines) - 1, 200}
	got := m.selectedText()
	for _, chrome := range []string{"▌ 01 YOU", "◆ 01 AI", "[TABLE 01]", "OP 01", "OP 02", "[OK]", "[ERR]", "❯", "╭", "╰"} {
		if strings.Contains(got, chrome) {
			t.Fatalf("copied ledger text still contains chrome %q:\n%s", chrome, got)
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
			t.Fatalf("copied ledger text missing %q:\n%s", want, got)
		}
	}
}

func TestCopyStripsSignalLedgerChromeAtNarrowWidth(t *testing.T) {
	m := buildV2LedgerModel(t, 60, 40)
	m.sel.has, m.sel.anchor, m.sel.head = true, point{0, 0}, point{len(m.lines) - 1, 200}
	got := m.selectedText()
	for _, chrome := range []string{"── ✓", "T01", "OP 02", "[TABLE 01]", "▌ 01 YOU", "◆ 01 AI"} {
		if strings.Contains(got, chrome) {
			t.Fatalf("narrow copied ledger text still contains chrome %q:\n%s", chrome, got)
		}
	}
	if !strings.Contains(got, "Check latency and fix the discount bug") {
		t.Fatalf("narrow copied ledger text missing prose:\n%s", got)
	}
}

func TestCopyStripsSignalLedgerChromePastNinetyNineOps(t *testing.T) {
	m := buildV2LedgerModel(t, 100, 40)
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
	for _, chrome := range []string{"▸ OP", "[OK]", "[ERR]", "[RUN]"} {
		if strings.Contains(got, chrome) {
			t.Fatalf("many-op copied ledger text still contains chrome %q", chrome)
		}
	}
}
