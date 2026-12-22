package ui

import (
	"fmt"
	"hash/fnv"
	"regexp"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const (
	tableFoldRows        = 12
	tableSepRowThreshold = 8
	tableNarrowWidth     = 70
	tableMaxBoxCols      = 5
)

type mdTable struct {
	token  string
	output string
}

var (
	tableSepCellRe = regexp.MustCompile(`^:?-{1,}:?$`)
	numericCellRe  = regexp.MustCompile(`^[+-]?\$?(?:\d{1,3}(?:,\d{3})*|\d+)(?:\.\d+)?(?:%|k|M|B|ms|s|m|h|L|KB|MB|GB|x)?$`)
	stripMdWrapRe  = regexp.MustCompile("(?s)\\*\\*([^*]+)\\*\\*|`([^`]+)`")
)

// extractMarkdownTables replaces GFM pipe tables outside fenced code blocks
// with placeholder tokens and renders each table as a readable box (or stacked
// key-value records on narrow terminals / wide column counts). It reports
// whether any table was folded so the owning block can toggle expansion.
func extractMarkdownTables(src string, width int, expand bool) (string, []mdTable, bool) {
	if !strings.Contains(src, "|") {
		return src, nil, false
	}
	lines := strings.Split(src, "\n")
	var out []string
	var tables []mdTable
	inFence := false
	anyFolded := false

	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			out = append(out, lines[i])
			continue
		}
		if !inFence && i+1 < len(lines) && looksLikeTableRow(lines[i]) {
			if aligns, ok := parseTableSeparator(lines[i+1]); ok {
				headers := splitTableRow(lines[i])
				if len(headers) == len(aligns) && len(headers) > 0 {
					var rows [][]string
					j := i + 2
					for j < len(lines) && looksLikeTableRow(lines[j]) {
						row := splitTableRow(lines[j])
						for len(row) < len(aligns) {
							row = append(row, "")
						}
						if len(row) > len(aligns) {
							row = row[:len(aligns)]
						}
						rows = append(rows, row)
						j++
					}
					if len(rows) > tableFoldRows && !expand {
						anyFolded = true
					}
					tok := fmt.Sprintf("TEVEUSTABLE%dEND", len(tables))
					idx := len(tables) + 1
					label := sMeta.Render(fmt.Sprintf("[TABLE %02d]", idx)) + sRule.Render(" DATA")
					tables = append(tables, mdTable{
						token:  tok,
						output: label + "\n" + renderTable(headers, aligns, rows, width, expand),
					})
					out = append(out, tok)
					i = j - 1
					continue
				}
			}
		}
		out = append(out, lines[i])
	}
	return strings.Join(out, "\n"), tables, anyFolded
}

// restoreMarkdownTables swaps each placeholder line for its rendered table.
// Replacing the entire line drops the trailing spaces Glamour pads onto
// paragraph lines so bottom borders never carry extra width.
func restoreMarkdownTables(rendered string, tables []mdTable) string {
	if len(tables) == 0 {
		return rendered
	}
	byToken := make(map[string]string, len(tables))
	for _, tb := range tables {
		byToken[tb.token] = tb.output
	}
	lines := strings.Split(rendered, "\n")
	for i, l := range lines {
		plain := strings.TrimSpace(ansi.Strip(l))
		if out, ok := byToken[plain]; ok {
			lines[i] = out
		}
	}
	return strings.Join(lines, "\n")
}

func looksLikeTableRow(line string) bool {
	t := strings.TrimSpace(line)
	return strings.Contains(t, "|") && len(t) > 1
}

func splitTableRow(line string) []string {
	t := strings.TrimSpace(line)
	t = strings.TrimPrefix(t, "|")
	t = strings.TrimSuffix(t, "|")
	parts := strings.Split(t, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(termSafe(parts[i]))
	}
	return parts
}

func parseTableSeparator(line string) ([]int, bool) {
	if !looksLikeTableRow(line) {
		return nil, false
	}
	cells := splitTableRow(line)
	if len(cells) == 0 {
		return nil, false
	}
	aligns := make([]int, len(cells))
	for i, c := range cells {
		if !tableSepCellRe.MatchString(c) {
			return nil, false
		}
		left := strings.HasPrefix(c, ":")
		right := strings.HasSuffix(c, ":")
		switch {
		case left && right:
			aligns[i] = 1 // center
		case right:
			aligns[i] = 2 // right
		default:
			aligns[i] = 0 // left
		}
	}
	return aligns, true
}

func isNumericCell(raw string) bool {
	s := strings.TrimSpace(raw)
	if s == "" {
		return false
	}
	s = stripMdWrapRe.ReplaceAllStringFunc(s, func(m string) string {
		if strings.HasPrefix(m, "**") && strings.HasSuffix(m, "**") {
			return m[2 : len(m)-2]
		}
		if strings.HasPrefix(m, "`") && strings.HasSuffix(m, "`") {
			return m[1 : len(m)-1]
		}
		return m
	})
	return numericCellRe.MatchString(strings.TrimSpace(s))
}

// resolveTableAligns keeps explicit GFM alignment and right-aligns columns
// whose non-empty cells are all numeric.
func resolveTableAligns(aligns []int, rows [][]string) ([]int, []bool) {
	cols := len(aligns)
	eff := make([]int, cols)
	isNum := make([]bool, cols)
	copy(eff, aligns)
	for c := 0; c < cols; c++ {
		nonEmpty, allNum := 0, true
		for _, r := range rows {
			if c >= len(r) || strings.TrimSpace(r[c]) == "" {
				continue
			}
			nonEmpty++
			if !isNumericCell(r[c]) {
				allNum = false
				break
			}
		}
		if nonEmpty > 0 && allNum {
			isNum[c] = true
			if eff[c] == 0 {
				eff[c] = 2
			}
		}
	}
	return eff, isNum
}

func renderTable(headers []string, aligns []int, rows [][]string, maxWidth int, expand bool) string {
	cols := len(headers)
	if maxWidth < tableNarrowWidth || cols > tableMaxBoxCols {
		return renderStackedTable(headers, aligns, rows, maxWidth, expand)
	}
	return renderBoxTableFolded(headers, aligns, rows, maxWidth, expand)
}

func renderBoxTable(headers []string, aligns []int, rows [][]string, maxWidth int) string {
	return renderBoxTableFolded(headers, aligns, rows, maxWidth, true)
}

func tableFoldFooter(more int) string {
	word := "rows"
	if more == 1 {
		word = "row"
	}
	return sMeta.Render(fmt.Sprintf("… +%d more %s · click / ctrl+o to expand", more, word))
}

func wrapTableCell(cell string, w int) []string {
	if w < 1 {
		w = 1
	}
	lines := strings.Split(ansi.Wordwrap(cell, w, ""), "\n")
	var split []string
	for _, l := range lines {
		if ansi.StringWidth(l) > w {
			split = append(split, strings.Split(ansi.Hardwrap(l, w, false), "\n")...)
		} else {
			split = append(split, l)
		}
	}
	if len(split) == 0 {
		return []string{""}
	}
	return split
}

func renderBoxTableFolded(headers []string, aligns []int, rows [][]string, maxWidth int, expand bool) string {
	cols := len(headers)
	shownRows := rows
	more := 0
	if !expand && len(rows) > tableFoldRows {
		shownRows = rows[:tableFoldRows]
		more = len(rows) - tableFoldRows
	}
	effAlign, isNum := resolveTableAligns(aligns, rows)

	styledHead := make([]string, cols)
	colW := make([]int, cols)
	minW := make([]int, cols)
	for c := 0; c < cols; c++ {
		h := termSafe(headers[c])
		styledHead[c] = styleTableCell(h, true, false)
		w := max(ansi.StringWidth(styledHead[c]), 1)
		colW[c] = w
		minW[c] = min(w, 4)
	}
	styledRows := make([][]string, len(shownRows))
	for r, row := range shownRows {
		styledRows[r] = make([]string, cols)
		for c := 0; c < cols; c++ {
			raw := ""
			if c < len(row) {
				raw = termSafe(row[c])
			}
			styledRows[r][c] = styleTableCell(raw, false, isNum[c])
			if w := ansi.StringWidth(styledRows[r][c]); w > colW[c] {
				colW[c] = w
			}
		}
	}

	// Budget: "│ " + cell + " │" => 3*cols + 1 chrome cells.
	avail := max(maxWidth-(3*cols+1), cols)
	total := 0
	for _, w := range colW {
		total += w
	}
	for total > avail {
		best := -1
		for c, w := range colW {
			if w > minW[c] && (best < 0 || w > colW[best]) {
				best = c
			}
		}
		if best < 0 {
			for c, w := range colW {
				if w > 1 && (best < 0 || w > colW[best]) {
					best = c
				}
			}
		}
		if best < 0 {
			break
		}
		colW[best]--
		total--
	}

	borderLine := func(left, mid, right, fill string, st func(...string) string) string {
		parts := make([]string, cols)
		for c, w := range colW {
			parts[c] = strings.Repeat(fill, w+2)
		}
		return st(left + strings.Join(parts, mid) + right)
	}

	vbar := sRule.Render("│")
	headBar := sTableHeader.Render("│")
	wrapRow := func(cells []string) ([][]string, int) {
		wrapped := make([][]string, cols)
		height := 1
		for c, cell := range cells {
			split := wrapTableCell(cell, colW[c])
			wrapped[c] = split
			if len(split) > height {
				height = len(split)
			}
		}
		return wrapped, height
	}

	paintRow := func(cells []string, isHeader bool) []string {
		wrapped, height := wrapRow(cells)
		out := make([]string, height)
		for lineIdx := 0; lineIdx < height; lineIdx++ {
			var b strings.Builder
			bar := vbar
			if isHeader {
				bar = headBar
			}
			b.WriteString(bar)
			for c := 0; c < cols; c++ {
				cellLine := ""
				if lineIdx < len(wrapped[c]) {
					cellLine = wrapped[c][lineIdx]
				}
				cw := ansi.StringWidth(cellLine)
				pad := max(colW[c]-cw, 0)
				leftPad, rightPad := 0, pad
				switch effAlign[c] {
				case 1:
					leftPad = pad / 2
					rightPad = pad - leftPad
				case 2:
					leftPad = pad
					rightPad = 0
				}
				if isHeader {
					b.WriteString(sTableHeader.Render(" " + strings.Repeat(" ", leftPad) + ansi.Strip(cellLine) + strings.Repeat(" ", rightPad) + " "))
				} else {
					b.WriteByte(' ')
					if leftPad > 0 {
						b.WriteString(strings.Repeat(" ", leftPad))
					}
					b.WriteString(cellLine)
					if rightPad > 0 {
						b.WriteString(strings.Repeat(" ", rightPad))
					}
					b.WriteByte(' ')
				}
				b.WriteString(bar)
			}
			out[lineIdx] = b.String()
		}
		return out
	}

	hasMultiline := false
	for _, row := range styledRows {
		if _, h := wrapRow(row); h > 1 {
			hasMultiline = true
			break
		}
	}
	useRowRules := hasMultiline || len(shownRows) > tableSepRowThreshold

	var lines []string
	lines = append(lines, borderLine("╭", "┬", "╮", "─", sRule.Render))
	lines = append(lines, paintRow(styledHead, true)...)
	lines = append(lines, borderLine("┣", "╋", "┫", "━", sTableRuleStrong.Render))
	for i, row := range styledRows {
		if useRowRules && i > 0 {
			lines = append(lines, borderLine("├", "┼", "┤", "─", sRule.Render))
		}
		lines = append(lines, paintRow(row, false)...)
	}
	lines = append(lines, borderLine("╰", "┴", "╯", "─", sRule.Render))
	if more > 0 {
		lines = append(lines, tableFoldFooter(more))
	}
	return strings.Join(lines, "\n")
}

// renderStackedTable renders each table row as aligned key-value pairs so
// narrow terminals and wide (>5 col) tables never crush cells into slivers.
func renderStackedTable(headers []string, aligns []int, rows [][]string, maxWidth int, expand bool) string {
	cols := len(headers)
	shownRows := rows
	more := 0
	if !expand && len(rows) > tableFoldRows {
		shownRows = rows[:tableFoldRows]
		more = len(rows) - tableFoldRows
	}
	_, isNum := resolveTableAligns(aligns, rows)

	cleanHeaders := make([]string, cols)
	keyW := 1
	for c, h := range headers {
		cleanHeaders[c] = stripTableMarkup(termSafe(h))
		if w := ansi.StringWidth(cleanHeaders[c]); w > keyW {
			keyW = w
		}
	}
	sep := "  "
	if maxWidth < 12 {
		sep = " "
	}
	if maxWidth < 6 {
		sep = ""
	}
	sepW := ansi.StringWidth(sep)
	keyCap := max((maxWidth-sepW)/3, 1)
	if maxWidth < 12 {
		keyCap = max((maxWidth-sepW)/2, 1)
	}
	if keyW > keyCap {
		keyW = keyCap
	}
	valW := max(maxWidth-keyW-sepW, 1)
	ruleW := min(max(maxWidth, 6), 44)

	var lines []string
	for r, row := range shownRows {
		tag := fmt.Sprintf("── %d ", r+1)
		rem := max(ruleW-ansi.StringWidth(tag), 0)
		ruleLine := tag + strings.Repeat("─", rem)
		if r == 0 {
			lines = append(lines, sRuleStrong.Render(truncate(ruleLine, max(maxWidth, 4))))
		} else {
			lines = append(lines, sRule.Render(truncate(ruleLine, max(maxWidth, 4))))
		}
		for c := 0; c < cols; c++ {
			keyLines := wrapTableCell(cleanHeaders[c], keyW)
			raw := ""
			if c < len(row) {
				raw = termSafe(row[c])
			}
			valStyled := styleTableCell(raw, false, isNum[c])
			valLines := wrapTableCell(valStyled, valW)
			h := max(len(keyLines), len(valLines))
			for li := 0; li < h; li++ {
				k := ""
				if li < len(keyLines) {
					k = keyLines[li]
				}
				kw := ansi.StringWidth(k)
				kpad := strings.Repeat(" ", max(keyW-kw, 0))
				v := ""
				if li < len(valLines) {
					v = valLines[li]
				}
				lines = append(lines, sLabel.Bold(true).Render(k)+kpad+sep+v)
			}
		}
	}
	if more > 0 {
		lines = append(lines, tableFoldFooter(more))
	}
	return strings.Join(lines, "\n")
}

func stripTableMarkup(s string) string {
	s = mdLinkRe.ReplaceAllString(s, "$1")
	s = stripMdWrapRe.ReplaceAllStringFunc(s, func(m string) string {
		if strings.HasPrefix(m, "**") && strings.HasSuffix(m, "**") {
			return m[2 : len(m)-2]
		}
		if strings.HasPrefix(m, "`") && strings.HasSuffix(m, "`") {
			return m[1 : len(m)-1]
		}
		return m
	})
	return s
}

var (
	cellCodeRe = regexp.MustCompile("`([^`]+)`")
	cellBoldRe = regexp.MustCompile(`\*\*([^*]+)\*\*`)
)

func styleTableCell(s string, header, numeric bool) string {
	if header {
		return stripTableMarkup(s)
	}
	if strings.TrimSpace(s) == "" {
		return sMeta.Render("—")
	}
	base := sTableCell
	if numeric {
		base = sTableNum
	}
	// Protect inline markdown spans while keeping plain text in sTableCell/sTableNum.
	s = mdLinkRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := mdLinkRe.FindStringSubmatch(m)
		if len(sub) != 3 || sub[1] == "" {
			return m
		}
		h := fnv.New32a()
		h.Write([]byte(sub[2]))
		return fmt.Sprintf("\x1b]8;id=%x;%s\x1b\\\x1b[4m%s\x1b[24m\x1b]8;;\x1b\\", h.Sum32(), sub[2], sub[1])
	})
	s = cellCodeRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := cellCodeRe.FindStringSubmatch(m)
		if len(sub) != 2 {
			return m
		}
		return sCodeInline.Render(sub[1])
	})
	s = cellBoldRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := cellBoldRe.FindStringSubmatch(m)
		if len(sub) != 2 {
			return m
		}
		return sBold.Render(sub[1])
	})
	if !strings.Contains(s, "\x1b") {
		return base.Render(s)
	}
	return s
}
