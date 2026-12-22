package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// designFixtures returns the canonical scenarios used to verify readability,
// hierarchy, width safety, and layout regressions across the design refresh.
func designFixtures() map[string]func(r *renderer, width int) string {
	return map[string]func(r *renderer, width int) string{
		"wide_table": func(r *renderer, width int) string {
			md := strings.Join([]string{
				"| Service | Owner | Latency | Status | Notes |",
				"| --- | --- | ---: | --- | --- |",
				"| auth-api | ทีมระบบ | 12.4ms | ok | กำลังทำงานปกติ |",
				"| billing | 中文团队 | 148.0ms | warn | Retry queue elevated · check logs |",
				"| search | platform | 3.1ms | ok |  |",
				"| worker | core | 210.5ms | fail | timeout 🎉 |",
				"| edge | infra | 8.9ms | ok | SARA AM ทำ คำ สำ |",
			}, "\n")
			return r.markdown(md, width)
		},
		"long_table": func(r *renderer, width int) string {
			var sb strings.Builder
			sb.WriteString("| # | File | Lines | Status |\n| ---: | --- | ---: | --- |\n")
			for i := 1; i <= 16; i++ {
				fmt.Fprintf(&sb, "| %d | internal/ui/file_%02d.go | %d | ok |\n", i, i, i*17)
			}
			return r.markdown(sb.String(), width)
		},
		"tool_output_30_lines": func(r *renderer, width int) string {
			var lines []string
			for i := 1; i <= 30; i++ {
				lines = append(lines, fmt.Sprintf("ok   pkg/service%02d\t0.%02ds", i, i*3%90))
			}
			now := time.Now()
			b := &block{
				kind: kindTool, name: "Bash", state: toolDone,
				input:    map[string]any{"command": "go test ./..."},
				result:   strings.Join(lines, "\n"),
				started:  now.Add(-2100 * time.Millisecond),
				finished: now,
			}
			return r.render(b, width)
		},
		"tool_error": func(r *renderer, width int) string {
			now := time.Now()
			b := &block{
				kind: kindTool, name: "Bash", state: toolFailed,
				input:    map[string]any{"command": "go test ./internal/ui"},
				result:   "Exit code 1\n--- FAIL: TestTable (0.01s)\n    table_test.go:42: overflowed width 80",
				started:  now.Add(-1400 * time.Millisecond),
				finished: now,
			}
			return r.render(b, width)
		},
		"multifile_diff": func(r *renderer, width int) string {
			diff := strings.Join([]string{
				"diff --git a/a.go b/a.go",
				"--- a/a.go",
				"+++ b/a.go",
				"@@ -10,4 +10,5 @@ func add(a, b int) int {",
				" \tif a < 0 {",
				"-\t\treturn 0",
				"+\t\treturn -a",
				"+\t\t// handle negative",
				" \t}",
				" \treturn a + b",
				"diff --git a/b.go b/b.go",
				"--- a/b.go",
				"+++ b/b.go",
				"@@ -1,3 +1,3 @@",
				" package ui",
				"-const maxRows = 8",
				"+const maxRows = 12",
			}, "\n")
			return strings.Join(unifiedDiff(diff, width), "\n")
		},
		"markdown_reply": func(r *renderer, width int) string {
			md := strings.Join([]string{
				"# Summary",
				"",
				"Updated the [design guide](https://example.com/design) and `styles.go`.",
				"",
				"## Changes",
				"",
				"> Always prefer semantic tokens over faint text for readable results.",
				"",
				"### Code",
				"",
				"```go",
				"func greet(name string) string {",
				"\treturn \"hello \" + name",
				"}",
				"```",
				"",
				"- First point that wraps nicely across multiple columns when narrow",
				"- Second point",
			}, "\n")
			return r.markdown(md, width)
		},
	}
}

// trimSnapshotText removes trailing padding spaces from each rendered line so
// golden files stay clean in git and do not depend on right-padding details.
func trimSnapshotText(s string) string {
	lines := strings.Split(strings.ReplaceAll(strings.TrimRight(s, "\n"), "\r\n", "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t\r")
	}
	return strings.Join(lines, "\n")
}

// TestDesignSnapshots verifies the canonical design scenarios render within
// width bounds and optionally writes/compares golden snapshots in testdata/.
// Run UPDATE_SNAP=1 go test ./internal/ui -run TestDesignSnapshots to refresh.
func TestDesignSnapshots(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	applyTheme(themes[0])
	defer applyTheme(themes[0])

	update := os.Getenv("UPDATE_SNAP") == "1"
	snapDir := filepath.Join("testdata", "design")
	for name, build := range designFixtures() {
		t.Run(name, func(t *testing.T) {
			r := &renderer{cwd: "/tmp/proj", spin: spinFrames[0]}
			out := build(r, 88)
			plainOut := trimSnapshotText(ansi.Strip(out))
			if strings.ContainsAny(plainOut, "ำຳ") {
				t.Fatalf("%s leaked raw SARA AM:\n%s", name, plainOut)
			}
			for i, l := range strings.Split(out, "\n") {
				if w := ansi.StringWidth(l); w > 88 {
					t.Fatalf("%s line %d overflowed width 88 (got %d): %q", name, i, w, ansi.Strip(l))
				}
			}
			if os.Getenv("SNAP") != "" {
				t.Logf("\n%s", plainOut)
			}
			if update {
				if err := os.MkdirAll(snapDir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(snapDir, name+".txt"), []byte(plainOut+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			p := filepath.Join(snapDir, name+".txt")
			want, err := os.ReadFile(p)
			if err != nil {
				if os.IsNotExist(err) {
					t.Fatalf("missing golden snapshot %s (run UPDATE_SNAP=1 go test ./internal/ui -run TestDesignSnapshots)", p)
				}
				t.Fatal(err)
			}
			if plainOut != trimSnapshotText(string(want)) {
				t.Fatalf("snapshot mismatch for %s:\n--- got ---\n%s\n--- want ---\n%s", name, plainOut, string(want))
			}
		})
	}
}
