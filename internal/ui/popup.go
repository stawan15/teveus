package ui

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type popupMode int

const (
	popNone    popupMode = iota
	popSlash             // filtered by the input box ("/…")
	popMention           // filtered by the input box ("@…")
	popPalette           // ctrl+k: has its own search field
	popPicker            // a titled choice list (model, effort, theme…)
	popReview            // a picker for reviewing a change before confirming it
	popInput             // a one-line text field (API keys, URLs)
	popSlider            // ordered levels on a track (slider.go)
)

type choice struct {
	label   string
	desc    string
	key     string   // shortcut or metadata shown on the right
	badge   string   // short highlighted tag, e.g. "free"
	aliases []string // short names that match exactly, e.g. "q" for /exit
	group   string
	value   string
	color   lipgloss.Color // label colour, for pickers whose choices differ in kind
	run     func(m *Model) tea.Cmd
	more    bool // left out of the list until the user types something to search for

	// toggle flips this row without leaving the list (space), which is how a
	// server is switched on and off in place. Rows without it do nothing on space.
	toggle func(m *Model) tea.Cmd
}

type popup struct {
	mode    popupMode
	title   string
	query   string
	all     []choice
	list    []choice
	sel     int
	flat    bool                     // don't group rows under headers
	ends    [2]string                // popSlider: what the low and high ends mean
	colors  []lipgloss.Color         // popSlider: one per level (default: the theme's spectrum)
	body    []string                 // popPicker: styled lines shown under the title
	accent  lipgloss.Color           // popPicker: frame and title colour, for boxes that need attention
	tag     string                   // popPicker: styled text beside the title (e.g. versions)
	hold    string                   // popPicker: value of a choice that can't be picked yet…
	holdEnd time.Time                // …until this time, so the body gets read
	preview func(m *Model, c choice) // called as the selection moves
	cancel  func(m *Model)           // called on esc
	back    func(m *Model) tea.Cmd   // popReview: esc returns here

	// mcp marks the /mcp picker: its server rows switch with space, in place,
	// and it reloads the list after each switch instead of closing.
	mcp bool

	// popInput
	hint   string
	masked bool
	submit func(m *Model, v string) tea.Cmd
}

func (p *popup) open() bool { return p.mode != popNone }

// held reports whether c can't be picked yet (see popup.hold).
func (p *popup) held(c choice) bool {
	return p.hold != "" && c.value == p.hold && time.Now().Before(p.holdEnd)
}

func (p *popup) close() { *p = popup{} }

func (p *popup) filter() {
	p.list = fuzzyFilter(p.all, p.query, p.mode == popMention)
	if p.sel >= len(p.list) {
		p.sel = max(len(p.list)-1, 0)
	}
}

func (p *popup) move(d int) {
	if len(p.list) > 0 {
		p.sel = (p.sel + d + len(p.list)) % len(p.list)
	}
}

func (p *popup) current() (choice, bool) {
	if p.sel < len(p.list) {
		return p.list[p.sel], true
	}
	return choice{}, false
}

// fuzzyFilter ranks by: exact prefix, then word-start match, then substring,
// then subsequence. For paths the file name counts more than the directory.
func fuzzyFilter(items []choice, q string, paths bool) []choice {
	words := strings.Fields(strings.ToLower(q))
	if len(words) == 0 {
		var shown []choice
		for _, it := range items {
			if !it.more {
				shown = append(shown, it)
			}
		}
		return shown
	}
	type scored struct {
		c     choice
		score int
	}
	var out []scored
	for _, it := range items {
		label := strings.ToLower(it.label)
		extra := strings.ToLower(it.desc + " " + it.group + " " + it.key + " " + it.badge)
		total, ok := 0, true
		// Every word must match: the label scores best, then the full name,
		// group, price or badge ("sonnet fable", "free", "openai mini").
		for _, w := range words {
			s, hit := fuzzyScore(w, label)
			for _, a := range it.aliases {
				if a == w {
					s, hit = 2000, true // "/q" → /exit first
				} else if strings.HasPrefix(a, w) && s < 1200 {
					s, hit = 1200, true
				}
			}
			if paths {
				if bs, ok := fuzzyScore(w, strings.ToLower(filepath.Base(it.label))); ok {
					s, hit = max(s, bs+50), true
				}
			}
			if !hit {
				if strings.Contains(extra, w) {
					s, hit = 300-strings.Index(extra, w)/4, true
				}
			}
			if !hit {
				ok = false
				break
			}
			total += s
		}
		if !ok {
			continue
		}
		if paths {
			total -= strings.Count(it.label, "/") * 2
		}
		out = append(out, scored{it, total})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score > out[j].score })
	res := make([]choice, 0, len(out))
	seen := map[string]bool{}
	for _, o := range out {
		if o.c.value != "" && (o.c.group == "Recent" || o.c.group == "Free") {
			continue // the same model is also listed under its maker
		}
		if o.c.value != "" && seen[o.c.value] {
			continue
		}
		seen[o.c.value] = true
		res = append(res, o.c)
	}
	return res
}

func fuzzyScore(q, t string) (int, bool) {
	t = strings.TrimPrefix(t, "/")
	switch {
	case strings.HasPrefix(t, q):
		return 1000 - len(t), true
	case strings.Contains(t, q):
		i := strings.Index(t, q)
		bonus := 0
		if i > 0 && !unicode.IsLetter(rune(t[i-1])) {
			bonus = 200 // starts a word: "rev" in "code-review"
		}
		return 500 + bonus - i - len(t), true
	}
	// subsequence, rewarding consecutive runs
	score, ti, run := 0, 0, 0
	for _, qc := range q {
		found := false
		for ti < len(t) {
			tc := rune(t[ti])
			ti++
			if tc == qc {
				run++
				score += 5 * run
				found = true
				break
			}
			run = 0
		}
		if !found {
			return 0, false
		}
	}
	return score - len(t), true
}

// enumArg extracts choices from argument hints like "<low|medium|high>".
var enumArg = regexp.MustCompile(`^[<\[]\s*([\w.-]+(?:\s*\|\s*[\w.-]+)+)\s*[>\]]$`)

func parseEnum(hint string) []string {
	m := enumArg.FindStringSubmatch(strings.TrimSpace(hint))
	if m == nil {
		return nil
	}
	var out []string
	for _, s := range strings.Split(m[1], "|") {
		out = append(out, strings.TrimSpace(s))
	}
	return out
}

func (m *Model) popupView() string {
	p := &m.pop
	pw := m.paneW()
	mg := m.paneMargin()
	if pw < 24 {
		mg = 0
	}
	width := max(pw-mg*2-2, 16)
	inner := max(width-4, 8)
	if p.mode == popSlider {
		return m.sliderView()
	}
	if p.mode == popInput {
		v := p.query
		if p.masked && v != "" {
			v = strings.Repeat("•", min(len([]rune(v)), inner-8))
		}
		lines := []string{sAccent.Bold(true).Render(glyphMark + " " + p.title)}
		if p.hint != "" {
			lines = append(lines, sLabel.Width(inner).Render(p.hint))
		}
		lines = append(lines, "", sAccent.Bold(true).Render(glyphPrompt+" ")+sContent.Render(v)+sAccent.Render("▏"),
			"", hints("enter", "confirm", "esc", "cancel", "ctrl+u", "clear"))
		inBox := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(cAccent).
			Padding(0, 1).Width(width)
		if mg > 0 {
			inBox = inBox.MarginLeft(mg)
		}
		return inBox.Render(strings.Join(lines, "\n"))
	}

	rows := 8
	if p.mode == popPicker || p.mode == popPalette {
		rows = max(8, min(18, (m.h-12)/2)) // long lists get room to breathe
	}
	if p.mode == popReview {
		rows = max(4, min(8, (m.h-16)/2))
	}

	var lines []string
	searchable := p.mode == popPalette || (p.mode == popPicker && (len(p.all) > 8 || p.query != ""))
	if p.title != "" || p.mode == popPalette || p.mode == popPicker || p.mode == popReview {
		title := termSafe(p.title)
		if title == "" {
			title = "Command palette"
		}
		head := sBold.Render(title)
		if p.accent != "" {
			head = lipgloss.NewStyle().Foreground(p.accent).Bold(true).Render(title)
		}
		if p.tag != "" {
			head += "   " + termSafe(p.tag)
		}
		countText := ""
		countTag := ""
		if len(p.all) > 12 {
			unique := map[string]bool{}
			for _, c := range p.all {
				unique[c.value+"\x00"+c.label] = true
				if c.value != "" {
					unique[c.value+"\x00"+c.label] = false
					unique[c.value] = true
				}
			}
			n := 0
			for _, v := range unique {
				if v {
					n++
				}
			}
			countText = fmt.Sprintf("%d", n)
			if p.query != "" {
				countText = fmt.Sprintf("%d/%d", len(p.list), n)
			}
			countTag = chip(countText, cDim)
		}
		if searchable && inner >= 28 {
			q := sMeta.Background(cSurfaceHi).Render("type to filter…")
			if p.query != "" {
				q = sContent.Background(cSurfaceHi).Render(termSafe(p.query))
			}
			barStyle := lipgloss.NewStyle().Background(cSurfaceHi)
			barLeft := barStyle.Foreground(cAccent).Bold(true).Render(" "+glyphPrompt+" ") + q + barStyle.Foreground(cAccent).Render("▏")
			if p.mode == popPicker && title != "" {
				barLeft = barStyle.Foreground(cText).Bold(true).Render(" "+title) + barStyle.Render("  ") + barLeft
			}
			barRight := ""
			if countText != "" {
				barRight = barStyle.Foreground(cDim).Render(" [" + countText + "] ")
			}
			gap := max(inner-lipgloss.Width(barLeft)-lipgloss.Width(barRight), 1)
			lines = append(lines, barLeft+barStyle.Render(strings.Repeat(" ", gap))+barRight)
			lines = append(lines, sRule.Render(strings.Repeat("─", max(inner, 1))))
		} else {
			if countTag != "" {
				head += "  " + countTag
			}
			lines = append(lines, head)
		}
		if p.hint != "" && (p.mode == popPicker || p.mode == popReview) {
			lines = append(lines, sLabel.Width(inner).Render(truncate(termSafe(p.hint), inner)))
		}
		for _, b := range p.body {
			lines = append(lines, lipgloss.NewStyle().Width(inner).Render(termSafe(b)))
		}
		if !searchable || len(p.body) > 0 || p.hint != "" {
			lines = append(lines, "")
		}
	}

	if len(p.list) == 0 {
		lines = append(lines, sDim.Render("  no matches"))
	}

	// Column widths come from the whole list so they don't jump while scrolling.
	labelW, metaW := 0, 0
	groups := map[string]int{}
	for _, c := range p.list {
		labelW = max(labelW, lipgloss.Width(termSafe(c.label)))
		metaW = max(metaW, lipgloss.Width(termSafe(c.key)))
		groups[c.group]++
	}
	labelW = min(labelW, max(inner/2-5, min(28, inner-12)))
	metaW = min(metaW, inner/4)
	grouped := p.query == "" && len(groups) > 1 && !p.flat
	// Indexed deck prefix "[01] " (5 cells) when there is room.
	showIdx := inner >= 36
	idxW := 0
	if showIdx {
		idxW = 5
	}

	// Scroll so the selection stays in view, counting group header lines.
	start := 0
	if p.sel >= rows {
		start = p.sel - rows + 1
	}
	end := min(start+rows, len(p.list))
	lastGroup := ""
	if start > 0 {
		lastGroup = p.list[start-1].group
	}
	for i := start; i < end; i++ {
		c := p.list[i]
		held := p.held(c)
		if held {
			c.desc = fmt.Sprintf("take a moment to read the above · %ds", int(time.Until(p.holdEnd).Seconds())+1)
		}
		if grouped && c.group != lastGroup {
			if i > start {
				lines = append(lines, "")
			}
			header := sLabel.Bold(true).Render(strings.ToUpper(termSafe(c.group)))
			if len(p.all) > 20 {
				header += sMeta.Render(fmt.Sprintf(" [%d]", groups[c.group]))
			}
			lines = append(lines, header)
		}
		lastGroup = c.group
		sel := i == p.sel
		st := func(x lipgloss.Style) lipgloss.Style {
			if sel {
				return sSelRow
			}
			return x
		}

		idxStr := ""
		if showIdx {
			idxStr = fmt.Sprintf("[%02d] ", i+1)
		}
		var marker, lab, dsc lipgloss.Style
		markText := "  "
		if sel {
			markText = glyphPrompt + " "
			marker, lab, dsc = sSelRow.Bold(true), sSelRow.Bold(true), sSelRow
		} else {
			marker, lab, dsc = sContent, sContent, sLabel
		}
		if c.color != "" && !sel {
			lab = lipgloss.NewStyle().Foreground(c.color)
		}
		if held {
			if sel {
				lab, dsc = sSelRow, sSelRow
			} else {
				lab, dsc = sMeta, sMeta
			}
		}
		label := truncate(termSafe(c.label), max(labelW, 4))
		label += strings.Repeat(" ", max(labelW-lipgloss.Width(label), 0))

		right := ""
		meta := termSafe(c.key)
		if !grouped && c.group != "" && p.mode == popPicker && len(groups) > 1 {
			meta = strings.TrimSpace(meta + "  " + c.group)
		}
		if c.badge != "" {
			if sel {
				right += sSelRow.Bold(true).Render("[" + termSafe(strings.ToUpper(c.badge)) + "]")
			} else {
				right += softPill(termSafe(c.badge), cDiffAdd, cGreen)
			}
			if meta != "" {
				right += st(sContent).Render("  ")
			}
		}
		if meta != "" {
			right += st(sMeta).Render(truncate(meta, max(metaW, 12)+20))
		}
		descW := max(inner-2-idxW-labelW-2-lipgloss.Width(right)-2, 0)
		desc := truncate(termSafe(c.desc), max(descW, 1))
		if descW == 0 {
			desc = ""
		}
		idxCell := ""
		if showIdx {
			idxCell = st(sMeta).Render(idxStr)
		}
		row := marker.Render(markText) + idxCell + lab.Render(label) + st(sContent).Render("  ") + dsc.Render(desc)
		gap := inner - lipgloss.Width(row) - lipgloss.Width(right)
		row += st(sContent).Render(strings.Repeat(" ", max(gap, 1))) + right
		lines = append(lines, row)
	}
	if len(p.list) > rows {
		var foot string
		if p.mcp {
			foot = hints("↑↓", "select", "space", "on/off", "esc", "close")
		} else {
			foot = hints("↑↓", "select", "enter", "run", "esc", "close")
		}
		lines = append(lines, sRule.Render(strings.Repeat("─", max(inner, 1))),
			sMeta.Render(fmt.Sprintf("[%02d/%02d]", p.sel+1, len(p.list)))+sRule.Render(" │ ")+foot)
	}
	frame := cBorder
	if p.mode == popPalette {
		frame = cAccent
	}
	if p.accent != "" {
		frame = p.accent
	}
	// Command-deck sharp frame. Fit rows first so Thai/Lao SARA AM never wraps
	// past the border.
	box := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(frame).
		Padding(0, 1).
		Width(width)
	if mg > 0 {
		box = box.MarginLeft(mg)
	}
	return box.Render(fitWidth(strings.Join(lines, "\n"), inner))
}
