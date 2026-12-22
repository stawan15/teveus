package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/stawan15/teveus/internal/agent"
	"github.com/stawan15/teveus/internal/backend"
)

const sidebarWidth = 26

// contentGeom returns the left padding and width of the centered reading
// column inside the main pane (capped at 100 columns so wide screens stay
// balanced and transcript, composer, popups, approvals, and status strip all
// share one left edge).
func (m *Model) contentGeom() (leftPad, contentW int) {
	pw := m.paneW()
	minPad := 2
	if pw < 48 {
		minPad = 1
	}
	if pw < 20 {
		minPad = 0
	}
	avail := max(pw-minPad*2, 1)
	contentW = min(avail, 100)
	if pw <= contentW {
		return 0, pw
	}
	leftPad = max((pw-contentW)/2, minPad)
	return leftPad, contentW
}

// paneW is the width of the main canvas (full width when the Left Rail is
// hidden or on narrow terminals).
func (m *Model) paneW() int {
	return max(m.w-m.sideW, 1)
}

// mastheadHeight is always 2 rows in v3: one single-line header plus one hairline rule.
func (m *Model) mastheadHeight() int {
	return 2
}

// topHeight is the chrome above the transcript viewport: the header,
// its hairline divider, and the optional multi-session tab strip.
func (m *Model) topHeight() int { return m.mastheadHeight() + m.tabsHeight() }

// layout sizes the viewport around the header, the bottom area (popup,
// composer or approval deck) and the status strip.
func (m *Model) layout() {
	if m.w == 0 {
		return
	}
	m.layoutWidths()
	m.layoutViewport(lipgloss.Height(m.bottomFitted()))
}

func (m *Model) layoutWidths() {
	m.sideW = 0
	if m.settings.ShowSide && m.w >= 60 {
		m.sideW = sidebarWidth
	}
	m.chatW = m.w - m.sideW
	_, contentW := m.contentGeom()
	// Reserve room for "┃ " (2), the "❯ " prompt (2), and 1 trailing pad cell.
	wantW := max(contentW-5, 10)
	if m.input.Width() != wantW {
		m.input.SetWidth(wantW)
	}
}

func (m *Model) layoutViewport(bottomH int) {
	vpH := m.h - m.topHeight() - 1 - bottomH
	m.vp.Width, m.vp.Height = m.chatW, max(vpH, 1)
}

// refresh re-renders the transcript into the viewport, following the
// bottom unless the user has scrolled up. Every block but the last is kept
// from the previous refresh, so a streamed chunk draws one block instead of
// rebuilding the whole session.
func (m *Model) refresh() {
	if m.w == 0 {
		return
	}
	follow := m.vp.AtBottom() || m.vp.TotalLineCount() <= m.vp.Height
	leftPad, contentW := m.contentGeom()
	gutter := strings.Repeat(" ", leftPad)
	width := contentW
	if width < 8 {
		gutter = ""
		width = max(m.chatW, 1)
	}
	// The last block is left out of the cache because streaming mutates it.
	// When the tail is a folded read-tool chain, keep the whole tail run out
	// of the prefix cache so a newly completed Read merges cleanly with it.
	cut := max(len(m.blocks)-1, 0)
	if !m.r.expand && len(m.blocks) > 0 && isReadTool(m.blocks[len(m.blocks)-1]) {
		for cut > 0 && isReadTool(m.blocks[cut-1]) {
			cut--
		}
	}
	// Keep the prefix only while the blocks in it are still the ones it was
	// drawn from and still say the same thing. A cache with no blocks holds
	// only the head (the welcome text), which the first block replaces.
	c := m.tc
	keep := c.width == width && c.expand == m.r.expand &&
		c.theme == theme.Name && len(c.blocks) <= cut &&
		(len(c.blocks) > 0 || len(m.blocks) == 0)
	for i := 0; keep && i < len(c.blocks); i++ {
		keep = c.blocks[i] == m.blocks[i] && !c.blocks[i].needsPaint(width)
	}
	var lines []string
	var starts []int
	base, rest := 0, ""
	if keep {
		base, rest = len(c.blocks), c.rest
		lines, starts = m.lines[:c.nLines], m.blockStart[:c.nStarts]
	} else {
		lines, starts = m.lines[:0], m.blockStart[:0]
		head := "\n"
		if len(m.blocks) == 0 {
			head = m.welcome(width)
		}
		lines, rest = appendText(lines, "", head, gutter)
	}
	m.warm(m.blocks[base:cut], width)
	saved := false
	var next prefixCache
	for i := base; i < len(m.blocks); i++ {
		if i == cut {
			saved = true
			next = prefixCache{nLines: len(lines), nStarts: len(starts), rest: rest,
				width: width, expand: m.r.expand, theme: theme.Name}
		}
		if i > 0 {
			// Proximity: consecutive tool calls sit together, turns breathe.
			// Pro is compact: blank lines only between turns.
			sep := "\n\n"
			switch {
			case m.blocks[i].kind == kindUser:
				// Generous breathing room opens a new human turn without extra clutter.
				sep = "\n\n\n"
			case m.blocks[i-1].kind == kindTool && m.blocks[i].kind == kindTool:
				sep = "\n"
			}
			lines, rest = appendText(lines, rest, sep, gutter)
		}
		if !m.r.expand && isReadTool(m.blocks[i]) {
			j := i + 1
			for j < len(m.blocks) && isReadTool(m.blocks[j]) {
				j++
			}
			if j-i >= 2 {
				rowStart := len(lines)
				for k := i; k < j; k++ {
					starts = append(starts, rowStart)
				}
				lines, rest = appendText(lines, rest, m.r.renderReadChain(m.blocks[i:j], width), gutter)
				i = j - 1
				continue
			}
		}
		starts = append(starts, len(lines))
		lines, rest = appendText(lines, rest, m.r.render(m.blocks[i], width), gutter)
	}
	if !saved {
		next = prefixCache{nLines: len(lines), nStarts: len(starts), rest: rest,
			width: width, expand: m.r.expand, theme: theme.Name}
	}
	next.blocks = append(m.tc.blocks[:base], m.blocks[base:cut]...)
	// The unterminated line and the blank line the transcript ends with are
	// only for display: the cache keeps the text they came from, so the next
	// block continues that line instead of starting a second copy of it.
	lines, _ = appendText(lines, rest, "\n", gutter)
	m.lines, m.blockStart, m.tc = lines, starts, next
	m.vp.SetLines(m.lines)
	if follow {
		m.vp.GotoBottom()
	}
}

// warm renders blocks that still need paint before the loop that joins them,
// spreading the work over the cores when there is enough of it. glamour keeps
// state inside a renderer, so each worker draws with its own; the blocks it
// fills are only read afterwards, by this goroutine.
//
// A resumed conversation is the case this is for: opening 3,000 saved blocks
// meant 3,000 markdown renders in a row, and most of the second it took.
func (m *Model) warm(blocks []*block, width int) {
	var todo []*block
	for _, b := range blocks {
		if b.needsPaint(width) {
			todo = append(todo, b)
		}
	}
	if len(todo) < 24 || runtime.GOMAXPROCS(0) < 2 {
		return // not worth the goroutines; render() will do these in the loop
	}
	workers := min(runtime.GOMAXPROCS(0), len(todo))
	var next atomic.Int64
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := renderer{cwd: m.r.cwd, expand: m.r.expand, spin: m.r.spin}
			for {
				i := int(next.Add(1) - 1)
				if i >= len(todo) {
					return
				}
				r.render(todo[i], width)
			}
		}()
	}
	wg.Wait()
}

// prefixCache is the transcript drawn up to the last block: how many lines it
// took, the blocks they came from, and the line still unterminated.
type prefixCache struct {
	blocks  []*block
	nLines  int
	nStarts int
	rest    string
	width   int
	expand  bool
	theme   string
}

// appendText splits text into transcript lines, continuing any unterminated
// line it started, and returns the unterminated remainder.
func appendText(lines []string, rest, text, gutter string) ([]string, string) {
	parts := strings.Split(rest+text, "\n")
	// Left margin added by hand: lipgloss would measure and pad every line of
	// the whole transcript on each streamed chunk. Tabs are replaced because
	// tab stops skew widths, and SARA AM is decomposed here before fitting.
	for _, p := range parts[:len(parts)-1] {
		lines = append(lines, gutter+strings.ReplaceAll(termSafe(p), "\t", "    "))
	}
	return lines, termSafe(parts[len(parts)-1])
}

func (m *Model) View() string {
	if m.w == 0 {
		return ""
	}
	// Size the transcript to what the bottom area needs right now, so a
	// popup opened from anywhere can never push the frame past the window.
	// Compute bottomFitted once and reuse it instead of rendering it twice.
	m.layoutWidths()
	bottom := m.bottomFitted()
	m.layoutViewport(lipgloss.Height(bottom))
	rightRows := make([]string, 0, m.h)
	if t := m.tabStrip(); t != "" {
		rightRows = append(rightRows, strings.Split(t, "\n")...)
	}
	rightRows = append(rightRows, m.chatLines()...)
	rightRows = append(rightRows, strings.Split(bottom, "\n")...)
	rightRows = append(rightRows, m.statusBar())
	bodyLines := rightRows
	mh := m.mastheadHeight()
	if m.sideW > 0 {
		// Left Index Rail: fixed m.sideW columns on the left with │ on column
		// m.sideW-1, followed by the main ledger canvas (m.chatW columns).
		bodyH := max(m.h-mh, 1)
		bodyLines = joinSideLines(m.sidebarLines(bodyH), rightRows, m.sideW)
	}
	rows := make([]string, 0, m.h+mh)
	rows = append(rows, m.mastheadLines()...)
	rows = append(rows, m.headerRule())
	rows = append(rows, bodyLines...)
	return m.clampLines(rows)
}

// joinSides puts the left pane and the right sidebar on the same rows, left to
// right. Every left row is fitted to exact leftW cells so the right sidebar's
// │ border stays on column leftW even when a block or prose line is shorter.
func joinSides(left, right string, leftW int) string {
	return strings.Join(joinSideLines(strings.Split(left, "\n"), strings.Split(right, "\n"), leftW), "\n")
}

// joinSideLines puts the transcript and the sidebar on the same rows, left to
// right, without joining and re-splitting strings.
func joinSideLines(l, r []string, leftW int) []string {
	out := make([]string, max(len(l), len(r)))
	pad := strings.Repeat(" ", max(leftW, 0))
	for i := range out {
		var a, b string
		if i < len(l) {
			a = l[i]
		}
		if w := lineWidth(a); w < leftW {
			a += pad[:leftW-w]
		} else if w > leftW {
			a = ansi.Truncate(a, leftW, "")
		}
		if i < len(r) {
			b = r[i]
		}
		out[i] = a + b
	}
	return out
}

// clampLines fits each row directly without a whole-frame Join+Split cycle.
func (m *Model) clampLines(lines []string) string {
	n := len(lines)
	if n > m.h {
		n = m.h
	}
	if cap(m.clamped) < n {
		m.clamped = make([]string, 0, n+8)
	}
	m.clamped = m.clamped[:n]
	for i := 0; i < n; i++ {
		m.clamped[i] = m.fitRow(termSafe(lines[i]))
	}
	return strings.Join(m.clamped, "\n")
}

// fitRow pads or cuts one frame row to the window width. Most rows are the
// same string from frame to frame (the sidebar, the header, the status bar)
// or differ in a way that leaves the width alone, and measuring a styled row
// means walking its graphemes — 21% of a frame before this cache.
func (m *Model) fitRow(l string) string {
	target := m.w // the width the row is fitted to
	if m.rowCache == nil {
		m.rowCache = make(map[string]string, 64)
	}
	if target != m.rowCacheW {
		for k := range m.rowCache {
			delete(m.rowCache, k)
		}
		m.rowCacheW, m.rowPad = target, strings.Repeat(" ", target)
	}
	if out, ok := m.rowCache[l]; ok {
		return out
	}
	out := l
	switch w := lineWidth(l); {
	case w > target:
		out = ansi.Truncate(l, target, "")
	case w < target:
		out = l + m.rowPad[w:]
	}
	if len(m.rowCache) >= 1024 {
		clear(m.rowCache)
	}
	m.rowCache[l] = out
	return out
}

// bottomFitted is the bottom area cut to leave room for the header, the
// status bar and a line of transcript. A frame taller than the window makes
// the terminal scroll, and every later frame lands in the wrong place.
func (m *Model) bottomFitted() string {
	b := m.bottomView()
	if lines := strings.Split(b, "\n"); len(lines) > m.bottomRoom() {
		// bottomView keeps the input box whole, so this only fires when the box
		// itself is taller than the room there is. Take whole rows off the top
		// rather than keeping the end, which would leave half a border behind.
		b = strings.Join(lines[len(lines)-m.bottomRoom():], "\n")
	}
	return b
}

type headerKey struct {
	w, h   int
	sideW  int
	cwd    string
	branch string
	model  string
	mode   string
	effort string
	theme  string
	agents int
}

func (m *Model) header() string {
	return strings.Join(m.mastheadLines(), "\n")
}

// mastheadLines renders the single-line Quiet Signal header (collapsing
// gracefully on narrow terminals below 60 columns).
func (m *Model) mastheadLines() []string {
	eff := ""
	if m.settings.Effort != "" {
		eff, _ = m.effortInUse()
	}
	key := headerKey{
		w: m.w, h: m.h, sideW: m.sideW, cwd: m.cwd, branch: m.branch,
		model: m.model, mode: m.mode, effort: eff,
		theme: theme.Name, agents: m.activeSubagents(),
	}
	if m.headerCache != "" && key == m.headerKeyUsed {
		return strings.Split(m.headerCache, "\n")
	}

	brand := " " + sAccent.Bold(true).Render(glyphMark) + " " + sBold.Render("TEVEUS")
	mode := lipgloss.NewStyle().Foreground(modeColor(m.mode)).Bold(true).Render(modeTag(m.mode))
	dot := sMeta.Render(" · ")

	fitLine := func(left, right string) string {
		rPad := " "
		gap := m.w - lipgloss.Width(left) - lipgloss.Width(right) - len(rPad)
		if gap < 1 {
			right = ""
			gap = max(m.w-lipgloss.Width(left)-len(rPad), 0)
		}
		return left + strings.Repeat(" ", gap) + right + rPad
	}

	var line string
	if m.w < 60 {
		left := brand
		if m.w >= 42 {
			left += "  " + mode
		}
		right := ""
		if m.model != "" && m.w >= 48 {
			cand := sContent.Render(shortModel(m.model))
			if lipgloss.Width(left)+lipgloss.Width(cand)+2 < m.w {
				right = cand
			}
		}
		line = fitLine(left, right)
	} else {
		left := brand + "  " + sLabel.Render(shortPath(m.cwd))
		if m.branch != "" && m.w >= 72 {
			left += dot + sMeta.Render(m.branch)
		}
		if active := m.activeSubagents(); active > 0 && m.w >= 96 {
			left += dot + sAccent2.Render(fmt.Sprintf("%s %d", glyphSub, active))
		}
		var rightParts []string
		rightParts = append(rightParts, mode)
		if eff != "" && m.w >= 78 {
			rightParts = append(rightParts, sMeta.Render("effort ")+sLabel.Render(eff))
		}
		if m.model != "" {
			rightParts = append(rightParts, sContent.Render(shortModel(m.model)))
		}
		right := strings.Join(rightParts, dot)
		// Drop optional pieces if the line gets tight so path + mode + model survive.
		if lipgloss.Width(left)+lipgloss.Width(right)+3 > m.w && eff != "" {
			rightParts = []string{mode}
			if m.model != "" {
				rightParts = append(rightParts, sContent.Render(shortModel(m.model)))
			}
			right = strings.Join(rightParts, dot)
		}
		if lipgloss.Width(left)+lipgloss.Width(right)+3 > m.w {
			left = brand + "  " + sLabel.Render(truncate(shortPath(m.cwd), max(m.w-lipgloss.Width(brand)-lipgloss.Width(right)-6, 8)))
		}
		line = fitLine(left, right)
	}
	m.headerCache, m.headerKeyUsed = line, key
	return []string{line}
}

// headerRule draws the masthead hairline crossbar, placing a clean ┬
// intersection directly above the Left Index Rail divider on column m.sideW-1.
func (m *Model) headerRule() string {
	if m.ruleCache != "" && m.ruleCacheW == m.w && m.ruleCacheSide == m.sideW && m.ruleCacheThm == theme.Name {
		return m.ruleCache
	}
	var line string
	if m.sideW > 0 && m.sideW < m.w {
		line = strings.Repeat("─", max(m.sideW-1, 0)) + "┬" + strings.Repeat("─", max(m.w-m.sideW, 0))
	} else {
		line = strings.Repeat("─", max(m.w, 1))
	}
	m.ruleCache = sRule.Render(line)
	m.ruleCacheW, m.ruleCacheSide, m.ruleCacheThm = m.w, m.sideW, theme.Name
	return m.ruleCache
}

// welcome renders the compact Quiet Signal boot sheet (no gradients, no boxes).
func (m *Model) welcome(width int) string {
	sheetW := min(max(width-4, 24), 66)
	rule := sRule.Render(strings.Repeat("─", sheetW))

	ver := m.cfg.Version
	titleLeft := sAccent.Bold(true).Render(glyphMark) + " " + sBold.Render("TEVEUS")
	if sheetW >= 46 {
		titleLeft += sLabel.Render("  quiet terminal coding assistant")
	}
	titleRight := ""
	if ver != "" {
		titleRight = sMeta.Render("v" + strings.TrimPrefix(ver, "v"))
	}
	tGap := max(sheetW-lipgloss.Width(titleLeft)-lipgloss.Width(titleRight), 1)
	head := titleLeft + strings.Repeat(" ", tGap) + titleRight

	engineStr := sLabel.Render("not connected")
	engineRight := keycap("/login")
	if m.engine == "api" {
		if m.model != "" {
			engineStr = sContent.Render(shortModel(m.model))
		} else {
			engineStr = sContent.Render("ready")
		}
		engineRight = sOpOK.Render("online")
	}
	modeStr := lipgloss.NewStyle().Foreground(modeColor(m.mode)).Bold(true).Render(modeLabel(m.mode))
	branchStr := sMeta.Render("—")
	if m.branch != "" {
		branchStr = sLabel.Render(truncate(m.branch, max(sheetW/3, 8)))
	}

	var body []string
	if sheetW >= 54 {
		colW := sheetW/2 - 2
		pair := func(k1, v1, k2, v2 string) string {
			left := sLabel.Render(fmt.Sprintf("  %-10s ", k1)) + v1
			if lw := lipgloss.Width(left); lw < colW+2 {
				left += strings.Repeat(" ", colW+2-lw)
			} else if lw > colW+2 {
				left = ansi.Truncate(left, colW+2, "")
			}
			right := sLabel.Render(fmt.Sprintf("%-7s ", k2)) + v2
			return left + right
		}
		eRow := sLabel.Render(fmt.Sprintf("  %-10s ", "engine")) + engineStr
		eGap := max(sheetW-lipgloss.Width(eRow)-lipgloss.Width(engineRight), 1)
		body = []string{
			pair("workspace", sContent.Render(truncate(shortPath(m.cwd), max(colW-11, 8))), "branch", branchStr),
			eRow + strings.Repeat(" ", eGap) + engineRight,
			pair("mode", modeStr, "keys", sMeta.Render("? help · ctrl+k palette")),
		}
	} else {
		keysLabel := "? help · ctrl+k palette"
		engShort := engineStr
		if sheetW < 38 {
			keysLabel = "? help · ctrl+k"
			if m.engine == "" {
				engShort = sLabel.Render("offline")
			}
		}
		body = []string{
			sLabel.Render("  workspace  ") + sContent.Render(truncate(shortPath(m.cwd), max(sheetW-14, 8))),
			sLabel.Render("  branch     ") + branchStr,
			sLabel.Render("  engine     ") + engShort + "  " + engineRight,
			sLabel.Render("  mode       ") + modeStr,
			sLabel.Render("  keys       ") + sMeta.Render(keysLabel),
		}
	}

	foot := "  " + sAccent.Bold(true).Render(glyphPrompt) + " " + sLabel.Render("type a request, @ file, / command, ! shell")
	if sheetW < 46 {
		foot = "  " + sAccent.Bold(true).Render(glyphPrompt) + " " + sLabel.Render("@ file · / cmd · ! shell")
	}

	lines := make([]string, 0, len(body)+5)
	lines = append(lines, head, rule)
	lines = append(lines, body...)
	lines = append(lines, rule, foot)

	blockLines := strings.Split(fitWidth(strings.Join(lines, "\n"), sheetW), "\n")
	for i, bl := range blockLines {
		if lw := ansi.StringWidth(bl); lw < sheetW {
			blockLines[i] = bl + strings.Repeat(" ", sheetW-lw)
		}
	}
	block := strings.Join(blockLines, "\n")
	top := max((m.vp.Height-len(blockLines))/2, 0)
	return strings.Repeat("\n", top) + lipgloss.PlaceHorizontal(width, lipgloss.Center, block)
}

func (m *Model) sidebarLines(height int) []string {
	_ = m.sidebar(height)
	return m.sideLines
}

func (m *Model) sidebar(height int) string {
	// Everything the Left Rail shows — model, mode, cost, tokens, usage bars —
	// stays the same while a reply streams, but the frame is redrawn many
	// times a second for the spinner. Cached on those values the redraws are
	// free, and comparing them is cheaper than building the section stack.
	sideW := m.sideW
	if sideW < 12 {
		sideW = min(sidebarWidth, max(m.w, 12))
	}
	mcpActive, mcpTools := 0, 0
	if eng, ok := m.client.(*agent.Engine); ok {
		for _, st := range eng.MCPStatus() {
			if st.State == "connected" && !st.Disabled {
				mcpActive++
				mcpTools += len(st.Tools)
			}
		}
	}
	subActive, subToks := 0, 0
	subLastStep := ""
	for _, sub := range m.subagents {
		if !sub.done {
			subActive++
		}
		subToks += sub.tokIn + sub.tokOut
		subLastStep = sub.step
	}
	touchedSig := ""
	if len(m.touchedFiles) > 0 {
		tf := m.touchedFiles[0]
		touchedSig = fmt.Sprintf("%d:%s:%d:%d", len(m.touchedFiles), tf.path, tf.added, tf.removed)
	}
	key := sideKey{
		height: height, sideW: sideW, model: m.model, mode: m.mode,
		cost: m.cost, tokIn: m.tokIn, tokOut: m.tokOut,
		tokCache: m.tokCache, turnIn: m.turnIn, turnOut: m.turnOut,
		lastTurnCost: m.lastTurnCost,
		context:      m.context, contextMax: m.contextMax, planTier: m.planTier,
		busy: m.busy, perms: len(m.perms),
		queue: len(m.queue), tasks: len(m.tasks), todos: len(m.todos),
		sessionID: m.sessionID, cwd: m.cwd, branch: m.branch,
		theme: theme.Name, effort: m.settings.Effort,
		skills: m.skillCount, mcpActive: mcpActive, mcpTools: mcpTools,
		blocks: len(m.blocks), subCount: len(m.subagents), subActive: subActive,
		subToks: subToks, subStep: subLastStep, touchedSig: touchedSig,
	}
	if m.sideCache != "" && key == m.sideKeyUsed {
		return m.sideCache
	}
	// 1-cell padding inside the 26-column rail leaves 23 cells for unclipped model names.
	padX := 1
	w := max(sideW-1-padX*2, 6)
	var s []string
	rule := sRule.Render(strings.Repeat("─", w))
	section := func(title, right string) {
		if len(s) > 0 {
			s = append(s, "", rule)
		}
		left := sLabel.Bold(true).Render(title)
		if right == "" {
			s = append(s, left)
			return
		}
		gap := max(w-ansi.StringWidth(left)-ansi.StringWidth(right), 1)
		s = append(s, left+strings.Repeat(" ", gap)+right)
	}
	kv := func(k, v string) string {
		lk := sLabel.Render(k)
		gap := max(w-ansi.StringWidth(lk)-ansi.StringWidth(v), 1)
		return lk + strings.Repeat(" ", gap) + v
	}

	section("Session", sMeta.Render(func() string {
		if m.sessionID == "" {
			return ""
		}
		id := strings.TrimPrefix(m.sessionID, "ses_")
		return id[:min(6, len(id))]
	}()))
	if m.model != "" {
		// Model sits on its own row. Split provider/name when needed so long
		// provider-qualified ids stay readable instead of clipping.
		model := shortModel(m.model)
		if provider, name, ok := strings.Cut(model, "/"); ok && name != "" && lipgloss.Width(provider+"/") <= w && lipgloss.Width(name) <= w {
			s = append(s, sLabel.Render(provider+"/"))
			s = append(s, sContent.Render(name))
		} else {
			s = append(s, wrapLines(model, w, sContent)...)
		}
	}
	s = append(s, kv("mode", lipgloss.NewStyle().Foreground(modeColor(m.mode)).Bold(true).Render(modeLabel(m.mode))))
	if m.settings.Effort != "" {
		lvl, capped := m.effortInUse()
		s = append(s, kv("effort", sContent.Render(lvl)))
		if capped {
			s = append(s, sMeta.Render("  "+m.settings.Effort+" capped"))
		}
	}
	liveIn, liveOut, liveCache := m.tokIn+m.turnIn, m.tokOut+m.turnOut, m.tokCache+m.turnCache
	if m.cost > 0 {
		costVal := sContent.Render(fmt.Sprintf("$%.3f", m.cost))
		if m.lastTurnCost > 0 && m.lastTurnCost < m.cost {
			costVal += sMeta.Render(fmt.Sprintf(" +%.3f", m.lastTurnCost))
		}
		s = append(s, kv("cost", costVal))
	}
	if liveIn+liveOut > 0 || m.cost == 0 {
		tokVal := sContent.Render(truncate("↑"+fmtTokens(liveIn)+" ↓"+fmtTokens(liveOut), max(w-7, 4)))
		s = append(s, kv("tokens", tokVal))
		if liveCache > 0 && liveIn > 0 {
			if pct := min(liveCache*100/liveIn, 100); pct > 0 {
				s = append(s, kv("cache", sContent.Render(fmt.Sprintf("%d%%", pct))))
			}
		}
	}

	// Usage (context + cache hit gauges with readable labels).
	if m.planTier != "" || m.context > 0 || m.contextMax > 0 {
		section("Usage", sMeta.Render(truncate(m.planTier, max(w-7, 4))))
		ctxLimit := 200000.0
		if m.contextMax > 0 {
			ctxLimit = float64(m.contextMax)
		}
		frac := float64(m.context) / ctxLimit
		pct := fmt.Sprintf(" %3.0f%%", min(frac*100, 100))
		barW := max(w-4-len(pct), 4)
		s = append(s, sLabel.Render("ctx ")+bar(frac, barW)+sContent.Render(pct))
		if m.contextMax > 0 {
			s = append(s, sMeta.Render(fmt.Sprintf("    %s / %s", fmtTokens(m.context), fmtTokens(m.contextMax))))
		}
		if liveIn > 0 && liveCache > 0 {
			cFrac := min(float64(liveCache)/float64(liveIn), 1.0)
			cPct := fmt.Sprintf(" %3.0f%%", cFrac*100)
			cBarW := max(w-4-len(cPct), 4)
			s = append(s, sLabel.Render("hit ")+bar(cFrac, cBarW)+sContent.Render(cPct))
		}
	}

	// Agents (shown once a subagent runs).
	if len(m.subagents) > 0 {
		tag := sMeta.Render(fmt.Sprintf("%d done", len(m.subagents)))
		if subActive > 0 {
			tag = sAccent2.Render(fmt.Sprintf("%d active", subActive))
		}
		section("Agents", tag)
		shown := 0
		for i := len(m.subagents) - 1; i >= 0 && shown < 3; i-- {
			sub := m.subagents[i]
			shown++
			var icon string
			switch {
			case !sub.done:
				icon = sAccent2.Render("◐")
			case sub.failed:
				icon = sRed.Render("✗")
			default:
				icon = sGreen.Render(glyphSub)
			}
			tot := sub.tokIn + sub.tokOut
			if !sub.done {
				s = append(s, truncate(icon+" "+sContent.Render(sub.desc), w))
				detail := sub.step
				if tot > 0 {
					detail += " · " + fmtTokens(tot)
				}
				s = append(s, truncate(sRule.Render("└ ")+sLabel.Render(detail), w))
			} else {
				tokStr := ""
				if tot > 0 {
					tokStr = sMeta.Render(fmtTokens(tot))
				}
				left := icon + " " + sLabel.Render(truncate(sub.desc, max(w-ansi.StringWidth(tokStr)-3, 6)))
				if tokStr != "" {
					gap := max(w-ansi.StringWidth(left)-ansi.StringWidth(tokStr), 1)
					s = append(s, left+strings.Repeat(" ", gap)+tokStr)
				} else {
					s = append(s, left)
				}
			}
		}
	}

	// Files (shown after edits/writes).
	if len(m.touchedFiles) > 0 {
		section("Files", sMeta.Render(fmt.Sprint(len(m.touchedFiles))))
		for i, tf := range m.touchedFiles {
			if i >= 4 {
				s = append(s, sMeta.Render(fmt.Sprintf("+%d more", len(m.touchedFiles)-4)))
				break
			}
			act := sYellow.Render("M")
			if tf.action == "+" {
				act = sGreen.Render("+")
			}
			delta := ""
			if tf.added > 0 {
				delta += sGreen.Render(fmt.Sprintf("+%d", tf.added))
			}
			if tf.removed > 0 {
				if delta != "" {
					delta += " "
				}
				delta += sRed.Render(fmt.Sprintf("-%d", tf.removed))
			}
			name := filepath.Base(tf.path)
			left := act + " " + sContent.Render(truncate(name, max(w-ansi.StringWidth(delta)-3, 6)))
			if delta != "" {
				gap := max(w-ansi.StringWidth(left)-ansi.StringWidth(delta), 1)
				s = append(s, left+strings.Repeat(" ", gap)+delta)
			} else {
				s = append(s, left)
			}
		}
	}

	// Plan (shown when tasks/todos exist).
	tasks := m.tasks
	if len(tasks) == 0 {
		tasks = todoTasks(m.todos)
	}
	if len(tasks) > 0 {
		done := 0
		for _, t := range tasks {
			if t.status == "completed" {
				done++
			}
		}
		section("Plan", sMeta.Render(fmt.Sprintf("%d/%d", done, len(tasks))))
		s = append(s, bar(float64(done)/float64(len(tasks)), max(w, 4)))
		for _, t := range taskLines(tasks) {
			s = append(s, truncate(t, w))
		}
	}

	// Right border sits on exact column m.sideW-1, separating the Left Index
	// Rail from the main ledger canvas.
	out := lipgloss.NewStyle().
		Width(sideW-1).Height(height).MaxHeight(height).
		Border(lipgloss.NormalBorder(), false, true, false, false).
		BorderForeground(cBorder).
		Padding(0, padX).
		Render(fitWidth(strings.Join(s, "\n"), w))
	m.sideCache, m.sideLines, m.sideKeyUsed = out, strings.Split(out, "\n"), key
	return out
}

// sideKey is what the sidebar depends on: everything its sections print.
type sideKey struct {
	height, sideW, perms, queue, tasks, todos    int
	model, mode                                  string
	cost, lastTurnCost                           float64
	tokIn, tokOut, tokCache, context, contextMax int
	planTier                                     string
	turnIn, turnOut                              int
	busy                                         bool
	sessionID, cwd, branch                       string
	theme, effort                                string
	skills, mcpActive, mcpTools, blocks          int
	subCount, subActive, subToks                 int
	subStep, touchedSig                          string
}

func todoTasks(input map[string]any) []task {
	todos, _ := input["todos"].([]any)
	var out []task
	for _, t := range todos {
		m, _ := t.(map[string]any)
		content, _ := m["content"].(string)
		status, _ := m["status"].(string)
		out = append(out, task{subject: content, status: status})
	}
	return out
}

func (m *Model) bottomView() string {
	if m.pop.mode == popReview {
		// The review needs the room the input would take.
		return m.popupView()
	}
	// The box the user types in is the part that must survive: it carries the
	// permission mode and the keys to answer, and half of it is worse than none.
	// Everything above it (the popup, the queue) is what gives way when the
	// window is short, so a tall popup can never cut the input in two.
	var below []string
	if len(m.perms) > 0 {
		below = append(below, m.permView())
	} else {
		if q := m.queueView(); q != "" {
			below = append(below, q)
		}
		below = append(below, m.inputView())
	}
	keep := strings.Join(below, "\n")
	room := m.bottomRoom() - lipgloss.Height(keep)
	if !m.pop.open() || room < 1 {
		return keep
	}
	var above []string
	if p := m.popupView(); room > 0 {
		if lines := strings.Split(p, "\n"); len(lines) > room {
			p = strings.Join(lines[:room], "\n")
		}
		above = append(above, p)
	}
	if len(above) == 0 {
		return keep
	}
	return lipgloss.JoinVertical(lipgloss.Left, append(above, keep)...)
}

// bottomRoom is the height the bottom area may take: everything but the
// header, its hairline divider, the tab strip, the status bar and a line of transcript.
func (m *Model) bottomRoom() int {
	return max(m.h-m.topHeight()-2, 1)
}

// queueView lists messages waiting for the current turn as quiet rows aligned
// with the reading column.
func (m *Model) queueView() string {
	leftPad, contentW := m.contentGeom()
	margin := strings.Repeat(" ", leftPad)
	var out []string
	for i, q := range m.queue {
		if i == 2 && len(m.queue) > 3 {
			out = append(out, margin+sMeta.Render(fmt.Sprintf("%s +%d more queued", glyphQueue, len(m.queue)-2)))
			break
		}
		q = strings.Join(strings.Fields(q), " ")
		out = append(out, margin+sAccent.Render(glyphQueue+" ")+sContent.Render(truncate(q, max(contentW-22, 8))))
	}
	if len(out) > 0 {
		out[0] += sMeta.Render("  ctrl+e edit")
	}
	return strings.Join(out, "\n")
}

// inputView draws the Quiet Signal composer: no full box — a single accent/mode
// left bar beside a calm Surface band aligned with the reading column.
func (m *Model) inputView() string {
	pw := m.paneW()
	leftPad, contentW := m.contentGeom()
	li := m.input.LineInfo()
	key := m.input.Value() + "\x00" + m.mode + "\x00" + theme.Name + "\x00" +
		fmt.Sprint(pw, "/", leftPad, "/", contentW, "/", m.input.Line(), "/", li.CharOffset, "/", li.ColumnOffset, "/", m.input.Height())
	if m.inputCache != "" && key == m.inputKey {
		return m.inputCache
	}
	col := modeColor(m.mode)
	bar := lipgloss.NewStyle().Foreground(col).Background(cSurface).Bold(true).Render("┃")
	space := lipgloss.NewStyle().Background(cSurface).Render(" ")
	margin := strings.Repeat(" ", leftPad)
	rightPadW := max(pw-leftPad-contentW, 0)
	rightPad := strings.Repeat(" ", rightPadW)
	innerW := max(contentW-2, 1)
	surfPad := lipgloss.NewStyle().Background(cSurface)

	rawLines := strings.Split(m.input.View(), "\n")
	lines := make([]string, 0, len(rawLines))
	bgOpen, bgClose, _ := strings.Cut(surfPad.Render(" "), " ")
	for _, rl := range rawLines {
		fitted := rl
		w := lineWidth(rl)
		if w > innerW {
			fitted = fitWidth(rl, innerW)
			w = lineWidth(fitted)
		}
		if w < innerW {
			fitted += strings.Repeat(" ", innerW-w)
		}
		if bgOpen != "" {
			// Restore the Surface band after any internal SGR reset so the
			// composer background runs seamlessly from bar to right edge.
			fitted = bgOpen + strings.ReplaceAll(fitted, "\x1b[0m", "\x1b[0m"+bgOpen) + bgClose
		}
		lines = append(lines, margin+bar+space+fitted+rightPad)
	}
	m.inputCache, m.inputKey = strings.Join(lines, "\n"), key
	return m.inputCache
}

// permDiffVisible reports whether the diff for this Edit/Write permission
// request is already visible right above the bottom prompt, so permView can
// stay compact instead of showing the same diff twice.
func (m *Model) permDiffVisible(p *backend.PermissionRequest) bool {
	if m.permFullDiff || p.ToolUseID == "" || !m.vp.AtBottom() {
		return false
	}
	switch p.ToolName {
	case "Edit", "MultiEdit", "Write":
	default:
		return false
	}
	tb := m.tools[p.ToolUseID]
	for i := max(len(m.blocks)-3, 0); i < len(m.blocks); i++ {
		if b := m.blocks[i]; b == tb || (b.kind == kindTool && b.id == p.ToolUseID) {
			return true
		}
	}
	return false
}

func (m *Model) permView() string {
	pw := m.paneW()
	p := m.perms[0]
	var in map[string]any
	json.Unmarshal(p.Input, &in)
	mg, contentW := m.contentGeom()
	boxW := max(contentW-2, 16)
	inner := max(boxW-2, 12)
	if pw < 24 {
		mg = 0
		boxW = max(pw-2, 14)
		inner = max(boxW-2, 8)
	}

	title := sYellow.Bold(true).Render("Approval") + sMeta.Render(" · ") + sBold.Render(displayName(p.ToolName))
	if p.Description != "" {
		room := inner - lipgloss.Width(title) - 3
		if room > 8 {
			title += sMeta.Render(" · ") + sLabel.Render(truncate(p.Description, room))
		}
	}
	compact := m.permDiffVisible(p)
	if compact {
		room := inner - lipgloss.Width(title) - 3
		if room > 18 {
			title += sMeta.Render(" · diff highlighted above")
		}
	}
	// Leave the prompt's frame, title and keys (6 lines), the header and
	// status bar, and a few transcript lines on screen.
	budget := max(m.h-14, 2)
	var body []string
	if !compact {
		switch p.ToolName {
		case "Bash":
			cmd, _ := in["command"].(string)
			body = clip(wrapLines("$ "+cmd, inner, sContent), min(8, budget))
		case "Edit", "MultiEdit":
			if d, ok := in["diff"].(string); ok {
				body = clip(unifiedDiff(d, inner), min(12, budget))
			} else {
				body = clip(m.r.editDiff(in, inner), min(12, budget))
			}
		case "Write":
			content, _ := in["content"].(string)
			body = clip(diffLines("", content, inner), min(10, budget))
		default:
			b, _ := json.MarshalIndent(in, "", "  ")
			body = clip(wrapLines(string(b), inner, sResultBody), min(8, budget))
		}
	}
	opts := []string{pill("y", cGreen) + sContent.Render(" allow once")}
	if hasSuggestions(p) {
		always := "always allow"
		if p.AlwaysLabel != "" {
			always = p.AlwaysLabel
		}
		opts = append(opts, pill("a", cAccent2)+sContent.Render(" "+termSafe(always)))
	}
	opts = append(opts, pill("n", cRed)+sContent.Render(" deny"))
	if p.ToolName == "Edit" || p.ToolName == "MultiEdit" || p.ToolName == "Write" {
		if compact {
			opts = append(opts, chip("d", cDim)+sLabel.Render(" full diff"))
		} else if m.permFullDiff {
			opts = append(opts, chip("d", cDim)+sLabel.Render(" compact"))
		}
	}
	keys := strings.Join(opts, "   ")
	if len(m.perms) > 1 {
		keys += sMeta.Render(fmt.Sprintf("   +%d waiting", len(m.perms)-1))
	}
	var contentLines []string
	if len(body) > 0 {
		contentLines = append(append([]string{title, sRule.Render(strings.Repeat("─", max(inner, 1)))}, body...), "", keys)
	} else {
		contentLines = []string{title, "", keys}
	}
	permBox := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(cYellow).
		Padding(0, 1).
		Width(boxW)
	if mg > 0 {
		permBox = permBox.MarginLeft(mg)
	}
	return permBox.Render(strings.Join(contentLines, "\n"))
}

// statusBar renders the quiet single-line status strip aligned to the reading column.
func (m *Model) statusBar() string {
	pw := m.paneW()
	leftPad, contentW := m.contentGeom()
	sep := sMeta.Render(" · ")
	modeWord := lipgloss.NewStyle().Foreground(modeColor(m.mode)).Render(modeLabel(m.mode))
	var left, right string
	switch {
	case len(m.perms) > 0:
		left = sYellow.Bold(true).Render("Approval") + " " + sLabel.Render("waiting")
		right = hints("y", "allow", "a", "always", "n", "deny")
	case m.pop.mode == popMention:
		left = sLabel.Render("files")
		right = hints("↑↓", "select", "tab", "insert", "esc", "close")
	case m.pop.mode == popSlider:
		left = sAccent.Bold(true).Render(glyphPrompt) + " " + sLabel.Render("adjust")
		right = hints("← →", "adjust", "enter", "save", "esc", "cancel")
	case m.pop.mode == popReview:
		left = sAccent.Bold(true).Render(glyphPrompt) + " " + sLabel.Render("review · nothing changes yet")
		right = hints("↑↓", "file", "enter", "restore all", "esc", "back")
	case m.pop.open():
		left = sAccent.Bold(true).Render(glyphPrompt) + " " + sLabel.Render("choose")
		right = hints("↑↓", "select", "enter", "run", "esc", "close")
	case m.busy:
		phase := sAccent.Bold(true).Render(m.phase + "…")
		left = sAccent.Render(m.r.spin) + " " + phase +
			sep + sLabel.Render(fmtDur(time.Since(m.turnStart)))
		if active := m.activeSubagents(); active > 0 {
			left += sep + sAccent2.Render(fmt.Sprintf("%s %s", glyphSub, plural(active, "%d agent")))
		}
		if m.turnIn+m.turnOut > 0 {
			left += sep + sLabel.Render("↑"+fmtTokens(m.turnIn)+" ↓"+fmtTokens(m.turnOut))
		}
		right = hints("esc×2", "stop", "ctrl+o", "details")
	case m.engine == "":
		left = sLabel.Bold(true).Render("offline") + sep + sLabel.Render("/login")
		right = hints("/login", "connect", "ctrl+k", "palette")
	default:
		left = sAccent.Bold(true).Render(glyphMark) + " " + sLabel.Render("ready") + sep + modeWord
		if sp := m.spendLine(); m.sideW == 0 && sp != "" && contentW >= 78 {
			left += sep + sMeta.Render(sp)
		}
		right = hints("ctrl+k", "palette", "ctrl+b", "rail", "?", "help")
	}
	if m.notice != "" && time.Since(m.noticeAt) < 4*time.Second {
		st := sYellow
		if m.noticeOK {
			st = sGreen
		}
		left += "   " + st.Render(m.notice)
	}
	margin := strings.Repeat(" ", leftPad)
	gap := contentW - lipgloss.Width(left) - lipgloss.Width(right)
	var line string
	if gap < 1 {
		line = truncate(left, contentW)
	} else {
		line = truncate(left+strings.Repeat(" ", gap)+right, contentW)
	}
	return truncate(margin+line, pw)
}

// spendLine is this session's use, and every session's when there are several.
func (m *Model) spendLine() string {
	here := spendLabel(m.cost, m.tokIn, m.tokOut)
	if all := m.totalSpend(); len(m.sessions) > 1 && all != "" && all != here {
		return strings.TrimSpace(here + " · " + all + " in all")
	}
	return here
}

func shortPath(p string) string {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, home) {
		p = "~" + strings.TrimPrefix(p, home)
	}
	if len(p) > 40 {
		p = "…/" + filepath.Join(filepath.Base(filepath.Dir(p)), filepath.Base(p))
	}
	return p
}

var modelDate = regexp.MustCompile(`-\d{8}$`)

// shortModel turns "gemini-3.5-flash-20251001" into "gemini-3.5-flash".
func shortModel(id string) string {
	return modelDate.ReplaceAllString(id, "")
}
