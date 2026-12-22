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
				{"sLabel", th.Dim, bg, 9.0},
				{"sMeta", th.Faint, bg, 6.0},
				{"sTableHeader", th.Text, headerBg, 7.0},
				{"sCodeBlock", th.Text, th.Surface, 7.0},
				{"sUser", th.Text, th.Surface, 7.0},
				{"sCodeInline", th.Text, th.SurfaceHi, 7.0},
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

// TestMarkdownColorRoles verifies that prose stays calm (inline code uses
// Text on SurfaceHi, headings preserve case and avoid blue confetti, links are
// the only Accent in prose) while code blocks carry full syntax colours.
func TestMarkdownColorRoles(t *testing.T) {
	applyTheme(themes[0])
	st := markdownStyle(false)
	if st.H2.Upper != nil && *st.H2.Upper {
		t.Fatal("H2 must preserve author's case (no Upper conversion)")
	}
	if st.H2.Color == nil || *st.H2.Color != theme.Text {
		t.Fatalf("H2 color = %v, want Text %s", st.H2.Color, theme.Text)
	}
	if st.H3.Color == nil || *st.H3.Color != theme.Text {
		t.Fatalf("H3 color = %v, want Text %s", st.H3.Color, theme.Text)
	}
	if st.H1.Color == nil || *st.H1.Color != theme.Accent {
		t.Fatalf("H1 color = %v, want Accent %s", st.H1.Color, theme.Accent)
	}
	if st.Code.Color == nil || *st.Code.Color != theme.Text {
		t.Fatalf("inline code color = %v, want Text %s (avoid accent confetti)", st.Code.Color, theme.Text)
	}
	if st.Code.BackgroundColor == nil || *st.Code.BackgroundColor != theme.SurfaceHi {
		t.Fatalf("inline code bg = %v, want SurfaceHi %s", st.Code.BackgroundColor, theme.SurfaceHi)
	}
	if st.Link.Color == nil || *st.Link.Color != theme.Accent {
		t.Fatalf("link color = %v, want Accent %s", st.Link.Color, theme.Accent)
	}
	ch := st.CodeBlock.Chroma
	if ch == nil {
		t.Fatal("code block chroma theme missing")
	}
	wantChroma := []struct {
		name string
		got  *string
		want string
	}{
		{"keyword", ch.Keyword.Color, theme.Blue},
		{"function", ch.NameFunction.Color, theme.Accent},
		{"string", ch.LiteralString.Color, theme.Green},
		{"number", ch.LiteralNumber.Color, theme.Yellow},
		{"type", ch.KeywordType.Color, theme.Accent2},
		{"comment", ch.Comment.Color, theme.Faint},
		{"background", ch.Background.BackgroundColor, theme.Surface},
	}
	for _, c := range wantChroma {
		if c.got == nil || *c.got != c.want {
			t.Errorf("chroma %s = %v, want %s", c.name, c.got, c.want)
		}
	}
}

// TestNoColorGlyphFallback verifies hierarchy stays legible with NO_COLOR /
// Ascii color profile using glyphs, weight, and simple rules — no brackets.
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
	receipt := renderTurnReceipt("2.1s · 3 tools · 1.2k in / 180 out", 80)
	tbl := renderBoxTable([]string{"Name", "Count"}, []int{0, 0}, [][]string{{"alpha", "42"}}, 80)

	for _, s := range []string{okTool, errTool, receipt, tbl} {
		if strings.Contains(s, "\x1b[") {
			t.Errorf("ANSI color sequence leaked in Ascii/NO_COLOR profile: %q", s)
		}
	}
	if !strings.Contains(okTool, glyphOp) || !strings.Contains(okTool, "✓") || !strings.Contains(okTool, "│") {
		t.Errorf("ok tool missing glyph/rule fallback:\n%s", okTool)
	}
	if !strings.Contains(errTool, glyphOp) || !strings.Contains(errTool, "✗") || !strings.Contains(errTool, "failed") || !strings.Contains(errTool, "│") {
		t.Errorf("error tool missing glyph/rule fallback:\n%s", errTool)
	}
	if !strings.Contains(receipt, "✓") || !strings.Contains(receipt, "2.1s") {
		t.Errorf("receipt missing glyph fallback:\n%s", receipt)
	}
	if !strings.Contains(tbl, "━") || !strings.Contains(ansi.Strip(tbl), "alpha") {
		t.Errorf("table missing strong header rule fallback:\n%s", tbl)
	}
}
