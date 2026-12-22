package ui

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func relLuminance(hex string) float64 {
	r, g, b := hexRGB(hex)
	ch := func(v int) float64 {
		c := float64(v) / 255.0
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(r) + 0.7152*ch(g) + 0.0722*ch(b)
}

func contrastRatio(fg, bg string) float64 {
	l1, l2 := relLuminance(fg), relLuminance(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func themeCanvasBg(t Theme) string {
	switch t.Name {
	case "signal":
		return "#0B0C0E"
	case "teal":
		return "#0B0F14"
	case "minimal":
		return "#0E1116"
	case "tokyo-night":
		return "#13141C"
	case "catppuccin":
		return "#181825"
	case "gruvbox":
		return "#1D2021"
	case "high-contrast":
		return "#000000"
	case "light":
		return "#FFFFFF"
	default:
		if t.Dark {
			return "#111111"
		}
		return "#FFFFFF"
	}
}

func TestThemeTokenContrast(t *testing.T) {
	if len(themes) != 8 {
		t.Fatalf("expected 8 themes, got %d", len(themes))
	}
	for _, th := range themes {
		t.Run(th.Name, func(t *testing.T) {
			bg := themeCanvasBg(th)
			headerBg := string(mix(lipgloss.Color(th.SurfaceHi), lipgloss.Color(th.Accent), 0.08))
			checks := []struct {
				name   string
				fg, bg string
				min    float64
			}{
				{"sContent", th.Text, bg, 7.0},
				{"sLabel", th.Dim, bg, 4.5},
				{"sMeta", th.Faint, bg, 3.5},
				{"sTableHeader", th.Text, headerBg, 7.0},
				{"sCodeBlock", th.Text, th.Surface, 7.0},
				{"sUser", th.Text, th.Surface, 7.0},
				{"sCodeInline", th.Accent2, th.SurfaceHi, 4.0},
				{"sErrorBody", th.Red, bg, 4.5},
				{"accent", th.Accent, bg, 4.5},
				{"accent2", th.Accent2, bg, 4.5},
				{"green", th.Green, bg, 4.5},
				{"yellow", th.Yellow, bg, 4.5},
				{"blue", th.Blue, bg, 4.5},
				{"sDiffAdd", th.Green, th.DiffAdd, 4.5},
				{"sDiffDel", th.Red, th.DiffDel, 4.5},
				{"sDiffAddHi", th.Text, th.DiffAddHi, 5.5},
				{"sDiffDelHi", th.Text, th.DiffDelHi, 5.5},
				{"onAccent", th.OnAccent, th.Accent, 4.5},
			}
			for _, ch := range checks {
				ratio := contrastRatio(ch.fg, ch.bg)
				if ratio < ch.min {
					t.Errorf("%s (%s on %s): contrast %.2f < %.2f", ch.name, ch.fg, ch.bg, ratio, ch.min)
				}
			}
		})
	}
}

// TestNoColorGlyphFallback verifies hierarchy stays legible with NO_COLOR /
// Ascii color profile using glyphs, rules, and alignment rather than color.
func TestNoColorGlyphFallback(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.Ascii)
	defer lipgloss.SetColorProfile(prev)
	applyTheme(themes[0])

	r := &renderer{cwd: "/tmp", spin: spinFrames[0]}
	now := time.Now()
	okTool := r.render(&block{
		kind: kindTool, name: "Bash", state: toolDone,
		input: map[string]any{"command": "go test ./..."}, result: "ok\nline2",
		started: now.Add(-2100 * time.Millisecond), finished: now,
	}, 80)
	errTool := r.render(&block{
		kind: kindTool, name: "Bash", state: toolFailed,
		input: map[string]any{"command": "go test ./..."}, result: "Exit code 1\nboom",
		started: now.Add(-1200 * time.Millisecond), finished: now,
	}, 80)
	receipt := renderTurnReceipt("Worked for 2.1s · 1.2k in / 180 out · 3 tools", 80)
	tbl := renderBoxTable([]string{"Name", "Count"}, []int{0, 0}, [][]string{{"alpha", "42"}}, 80)

	for _, s := range []string{okTool, errTool, receipt, tbl} {
		if strings.Contains(s, "\x1b[") {
			t.Errorf("ANSI color sequence leaked in Ascii/NO_COLOR profile: %q", s)
		}
	}
	if !strings.Contains(okTool, glyphOp) || !strings.Contains(okTool, "[OK]") || !strings.Contains(okTool, "│") {
		t.Errorf("ok tool missing glyph/tag/rule fallback:\n%s", okTool)
	}
	if !strings.Contains(errTool, glyphOp) || !strings.Contains(errTool, "[ERR]") || !strings.Contains(errTool, "│") {
		t.Errorf("error tool missing glyph/tag/rule fallback:\n%s", errTool)
	}
	if !strings.Contains(receipt, "──") || !strings.Contains(receipt, "✓") {
		t.Errorf("receipt missing rule/glyph fallback:\n%s", receipt)
	}
	if !strings.Contains(tbl, "━") || !strings.Contains(ansi.Strip(tbl), "alpha") {
		t.Errorf("table missing strong header rule fallback:\n%s", tbl)
	}
}
