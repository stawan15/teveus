package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Theme is a complete palette. Backgrounds are left to the terminal except
// for diff lines, surface bands, deck highlights and active tags so frames stay tiny.
type Theme struct {
	Name      string
	Dark      bool
	Accent    string
	Accent2   string
	Text      string
	Dim       string
	Faint     string
	Border    string // quiet hairlines for dividers and resting frames
	Surface   string // user prompt strips, code blocks, soft containers
	SurfaceHi string // elevated tags, inline code chips, search bar, table header tint
	Green     string
	Red       string
	Yellow    string
	Blue      string
	DiffAdd   string
	DiffAddHi string // intra-line added token emphasis
	DiffDel   string
	DiffDelHi string // intra-line removed token emphasis
	OnAccent  string // dark/light ink drawn on top of accent bands
}

var themes = []Theme{
	// Signal Ledger (v2 default): Ink & Signal — ink canvas, warm paper text,
	// copper primary signal, ice secondary signal.
	{Name: "signal", Dark: true, Accent: "#FF9A52", Accent2: "#8BD3FF", Text: "#F0EBE1", Dim: "#B6AFA3", Faint: "#858078",
		Border: "#3B404A", Surface: "#15171B", SurfaceHi: "#23262D",
		Green: "#7ED9A0", Red: "#FF6B6B", Yellow: "#F4C56A", Blue: "#7FB8FF",
		DiffAdd: "#241B12", DiffAddHi: "#422E19", DiffDel: "#2B1517", DiffDelHi: "#4D2024", OnAccent: "#0B0C0E"},
	{Name: "teal", Dark: true, Accent: "#4FE3C1", Accent2: "#A594FF", Text: "#ECEFF4", Dim: "#A3B0C2", Faint: "#748296",
		Border: "#3A485C", Surface: "#121821", SurfaceHi: "#1B2432",
		Green: "#6EE7B7", Red: "#FB7185", Yellow: "#F5C451", Blue: "#7CC7FF",
		DiffAdd: "#102921", DiffAddHi: "#1B4B39", DiffDel: "#2D141C", DiffDelHi: "#542030", OnAccent: "#05110E"},
	{Name: "minimal", Dark: true, Accent: "#7DD3FC", Accent2: "#A5B4FC", Text: "#ECEFF4", Dim: "#9CA5B4", Faint: "#6E7787",
		Border: "#3A4352", Surface: "#14181E", SurfaceHi: "#1C212A",
		Green: "#86EFAC", Red: "#FCA5A5", Yellow: "#FDE68A", Blue: "#93C5FD",
		DiffAdd: "#102820", DiffAddHi: "#1A4435", DiffDel: "#2C161D", DiffDelHi: "#4E2230", OnAccent: "#0B0F14"},
	{Name: "tokyo-night", Dark: true, Accent: "#7AA2F7", Accent2: "#BB9AF7", Text: "#C8D3F5", Dim: "#959EC4", Faint: "#6E77A0",
		Border: "#3E4563", Surface: "#1B1E2E", SurfaceHi: "#262B42",
		Green: "#9ECE6A", Red: "#F7768E", Yellow: "#E0AF68", Blue: "#7DCFFF",
		DiffAdd: "#1B2E24", DiffAddHi: "#284B36", DiffDel: "#331D29", DiffDelHi: "#55283C", OnAccent: "#13141C"},
	{Name: "catppuccin", Dark: true, Accent: "#CBA6F7", Accent2: "#F5C2E7", Text: "#CDD6F4", Dim: "#A6ADC8", Faint: "#7F849C",
		Border: "#45475A", Surface: "#232334", SurfaceHi: "#313244",
		Green: "#A6E3A1", Red: "#F38BA8", Yellow: "#F9E2AF", Blue: "#89B4FA",
		DiffAdd: "#1E3328", DiffAddHi: "#2E523D", DiffDel: "#38212E", DiffDelHi: "#5B2D41", OnAccent: "#181825"},
	{Name: "gruvbox", Dark: true, Accent: "#FE8019", Accent2: "#D3869B", Text: "#EBDBB2", Dim: "#BDAE93", Faint: "#928374",
		Border: "#504945", Surface: "#282625", SurfaceHi: "#3C3836",
		Green: "#B8BB26", Red: "#FB4934", Yellow: "#FABD2F", Blue: "#83A598",
		DiffAdd: "#2B3018", DiffAddHi: "#444D22", DiffDel: "#381C1B", DiffDelHi: "#5E2825", OnAccent: "#1D2021"},
	// High contrast: pure white text and saturated accents for low vision
	// or bright rooms.
	{Name: "high-contrast", Dark: true, Accent: "#FFB86B", Accent2: "#7FD7FF", Text: "#FFFFFF", Dim: "#D4D4D4", Faint: "#8A8A8A",
		Border: "#525252", Surface: "#1E1E1E", SurfaceHi: "#303030",
		Green: "#5CFF8A", Red: "#FF6B6B", Yellow: "#FFE45C", Blue: "#6BB8FF",
		DiffAdd: "#0F3D1E", DiffAddHi: "#1B6B34", DiffDel: "#471010", DiffDelHi: "#7A1B1B", OnAccent: "#000000"},
	{Name: "light", Dark: false, Accent: "#A34728", Accent2: "#2B658E", Text: "#1F1C19", Dim: "#5B534B", Faint: "#766D64",
		Border: "#CFC6BA", Surface: "#F3EEE7", SurfaceHi: "#E6DFD6",
		Green: "#1D6E42", Red: "#A92F22", Yellow: "#8F5900", Blue: "#1E5494",
		DiffAdd: "#DFF3E5", DiffAddHi: "#B5E4C5", DiffDel: "#FBE2DE", DiffDelHi: "#F2B8B0", OnAccent: "#FFFFFF"},
}

func themeByName(name string) (Theme, bool) {
	for _, t := range themes {
		if t.Name == name {
			return t, true
		}
	}
	return themes[0], false
}

// Ledger glyphs used across the masthead, rail, transcript, and command deck.
const (
	glyphMark    = "▚"
	glyphPrompt  = "❯"
	glyphTurnUsr = "▌"
	glyphTurnAI  = "◆"
	glyphOp      = "▸"
	glyphSub     = "◇"
	glyphQueue   = "↳"
	glyphSegOn   = "▰"
	glyphSegOff  = "▱"
)

var (
	theme Theme

	cAccent, cAccent2, cText, cDim, cFaint, cBorder, cSurface, cSurfaceHi, cSel lipgloss.Color
	cGreen, cRed, cYellow, cBlue, cOnAccent                                     lipgloss.Color
	cDiffAdd, cDiffAddHi, cDiffDel, cDiffDelHi                                  lipgloss.Color

	sText, sDim, sFaint, sBorder, sAccent, sAccent2, sBold lipgloss.Style
	sGreen, sRed, sYellow, sTool                           lipgloss.Style
	sUser, sDiffAdd, sDiffAddHi, sDiffDel, sDiffDelHi      lipgloss.Style
	sKey                                                   lipgloss.Style

	// Semantic tokens: primary content uses brightest contrast; dim/faint
	// tokens are reserved strictly for labels and metadata.
	sContent, sLabel, sMeta, sRule, sRuleStrong      lipgloss.Style
	sTableHeader, sTableCell, sTableNum              lipgloss.Style
	sTableRuleStrong                                 lipgloss.Style
	sResultBody, sErrorBody, sCodeBlock, sCodeInline lipgloss.Style
	sSelRow, sOpOK, sOpErr, sOpRun, sTurnUsrBar      lipgloss.Style
)

func applyTheme(t Theme) {
	theme = t
	c := func(s string) lipgloss.Color { return lipgloss.Color(s) }
	cAccent, cAccent2, cText = c(t.Accent), c(t.Accent2), c(t.Text)
	cDim, cFaint, cBorder = c(t.Dim), c(t.Faint), c(t.Border)
	cSurface, cSurfaceHi = c(t.Surface), c(t.SurfaceHi)
	cGreen, cRed, cYellow, cBlue, cOnAccent = c(t.Green), c(t.Red), c(t.Yellow), c(t.Blue), c(t.OnAccent)
	cDiffAdd, cDiffAddHi = c(t.DiffAdd), c(t.DiffAddHi)
	cDiffDel, cDiffDelHi = c(t.DiffDel), c(t.DiffDelHi)
	cSel = cAccent // command-deck selected row uses inverse accent band with dark ink

	fg := func(col lipgloss.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(col) }
	sText, sDim, sFaint, sBorder = fg(cText), fg(cDim), fg(cFaint), fg(cBorder)
	sAccent, sAccent2 = fg(cAccent), fg(cAccent2)
	sBold = fg(cText).Bold(true)
	sGreen, sRed, sYellow = fg(cGreen), fg(cRed), fg(cYellow)
	sTool = fg(cText).Bold(true)

	sContent = fg(cText)
	sLabel = fg(cDim)
	sMeta = fg(cFaint)
	sRule = fg(cBorder)
	sRuleStrong = fg(mix(cBorder, cText, 0.30))
	sTableRuleStrong = fg(mix(cBorder, cAccent, 0.55))
	tableHeadBg := mix(cSurfaceHi, cAccent, 0.14)
	sTableHeader = lipgloss.NewStyle().Background(tableHeadBg).Foreground(cText).Bold(true)
	sTableCell = fg(cText)
	sTableNum = fg(cText)
	sResultBody = fg(cText)
	sErrorBody = fg(cRed)
	sCodeBlock = lipgloss.NewStyle().Background(cSurface).Foreground(cText)
	sCodeInline = lipgloss.NewStyle().Background(cSurfaceHi).Foreground(cAccent2)

	sSelRow = lipgloss.NewStyle().Background(cAccent).Foreground(cOnAccent)
	sOpOK = fg(cGreen).Bold(true)
	sOpErr = fg(cRed).Bold(true)
	sOpRun = fg(cAccent).Bold(true)
	sTurnUsrBar = lipgloss.NewStyle().Background(cSurface).Foreground(cAccent).Bold(true)

	sUser = lipgloss.NewStyle().
		Background(cSurface).
		Foreground(cText)
	sDiffAdd = lipgloss.NewStyle().Background(cDiffAdd).Foreground(cGreen)
	sDiffAddHi = lipgloss.NewStyle().Background(cDiffAddHi).Foreground(cText).Bold(true)
	sDiffDel = lipgloss.NewStyle().Background(cDiffDel).Foreground(cRed)
	sDiffDelHi = lipgloss.NewStyle().Background(cDiffDelHi).Foreground(cText).Bold(true)
	sKey = lipgloss.NewStyle().Background(cSurfaceHi).Foreground(cText).Bold(true).Padding(0, 1)
}

func init() { applyTheme(themes[0]) }

// modeColor gives each permission mode a distinct identity, used for the
// composer frame and the [MODE] tag so the current mode is always visible.
func modeColor(mode string) lipgloss.Color {
	switch mode {
	case "acceptEdits":
		return cGreen
	case "plan":
		return cAccent2
	case "auto":
		return cYellow
	case "bypassPermissions", "dontAsk":
		return cRed
	}
	return cAccent
}

// modeLabel names permission modes in plain words.
func modeLabel(mode string) string {
	switch mode {
	case "acceptEdits":
		return "auto-edit"
	case "plan":
		return "plan only"
	case "auto":
		return "autopilot"
	case "bypassPermissions":
		return "no limits"
	case "dontAsk":
		return "don't ask"
	}
	return "ask first"
}

// modeTag returns the bracketed uppercase ledger tag for a permission mode.
func modeTag(mode string) string {
	switch mode {
	case "acceptEdits":
		return "[AUTO-EDIT]"
	case "plan":
		return "[PLAN]"
	case "auto":
		return "[AUTOPILOT]"
	case "bypassPermissions":
		return "[NO-LIMITS]"
	case "dontAsk":
		return "[DONT-ASK]"
	}
	return "[ASK]"
}

func modeHelp(mode string) string {
	switch mode {
	case "acceptEdits":
		return "file edits run without asking"
	case "plan":
		return "read-only: the agent plans, no changes"
	case "auto":
		return "every tool runs without asking"
	case "bypassPermissions":
		return "everything runs without asking"
	}
	return "asks before edits and commands"
}

// bracketTag renders a bracketed status/label token that stays legible with
// NO_COLOR because the brackets carry structure without relying on background fills.
func bracketTag(text string, fg lipgloss.Color) string {
	return lipgloss.NewStyle().Foreground(fg).Bold(true).Render("[" + text + "]")
}

// pill renders a solid inverse signal tag (used for key emphasis on command decks).
func pill(text string, bg lipgloss.Color) string {
	return lipgloss.NewStyle().Background(bg).Foreground(cOnAccent).Bold(true).Render("[" + strings.TrimSpace(text) + "]")
}

// chip renders a quiet bracketed badge (engine, subagent count, compact key).
func chip(text string, fg lipgloss.Color) string {
	return lipgloss.NewStyle().Foreground(fg).Bold(true).Render("[" + text + "]")
}

// softPill renders a low-glare bracketed status tag (e.g. [ERR]).
func softPill(text string, bg, fg lipgloss.Color) string {
	return lipgloss.NewStyle().Background(bg).Foreground(fg).Bold(true).Render("[" + strings.ToUpper(text) + "]")
}

// keycap renders a bracketed key token such as "[ctrl+k]".
func keycap(k string) string { return sKey.Render("[" + k + "]") }

// hints renders "[key] label" pairs separated by " │ " for the command-deck
// status strip so shortcuts stay crisp and NO_COLOR-legible.
func hints(pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, sLabel.Render("["+pairs[i]+"]")+" "+sMeta.Render(pairs[i+1]))
	}
	return strings.Join(parts, sRule.Render(" │ "))
}

func hexRGB(h string) (int, int, int) {
	var r, g, b int
	fmt.Sscanf(strings.TrimPrefix(h, "#"), "%02x%02x%02x", &r, &g, &b)
	return r, g, b
}

func lerp(a, b int, t float64) int { return a + int(float64(b-a)*t) }

// mix blends two hex colours.
func mix(a, b lipgloss.Color, t float64) lipgloss.Color {
	r1, g1, b1 := hexRGB(string(a))
	r2, g2, b2 := hexRGB(string(b))
	return lipgloss.Color(fmt.Sprintf("#%02X%02X%02X", lerp(r1, r2, t), lerp(g1, g2, t), lerp(b1, b2, t)))
}

// bar draws a segmented instrument gauge (▰▰▱▱) for a 0..1 fraction with no gradients.
func bar(frac float64, width int) string {
	return segGauge(frac, width)
}

func segGauge(frac float64, width int) string {
	frac = max(0, min(frac, 1))
	width = max(width, 1)
	filled := int(frac*float64(width) + 0.5)
	onStyle := sAccent
	if frac > 0.8 {
		onStyle = sRed
	}
	return onStyle.Render(strings.Repeat(glyphSegOn, filled)) +
		sMeta.Render(strings.Repeat(glyphSegOff, width-filled))
}
