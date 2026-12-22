# Design System — Terminal-Native Editorial (v1 baseline)

> **Note:** This v1 spec documents the `v0.40.0` readability baseline (semantic tokens, Table v2, tool result slabs, contrast targets). The active visual identity is specified in [design-v3.md](design-v3.md) (*Quiet Signal*); [design-v2.md](design-v2.md) (*Signal Ledger*) is superseded.

teveus aims for a restrained, high-contrast, terminal-native editorial aesthetic: an instrument you can scan quickly at 80–120 columns without visual noise.

**Anti AI-slop rules:**
- No gradients in content (the brand mark on the welcome screen is the sole exception).
- No decorative emoji in UI chrome.
- No box-everything: rounded borders are reserved for interactive UI (composer, approvals, pickers, popups) and structured data tables.
- No neon glow. One accent colour plus semantic status colours (green/red/yellow/blue).

## Principles

1. **Content > chrome.** Rules appear only where they group or separate distinct structures.
2. **Clear figure-ground.** Primary content is brightest. Dim/faint styles are strictly for metadata, labels, and hints — never for table cells, command arguments, or tool result output.
3. **Proximity and continuity.** Blocks flow header → body → footer, with consistent left edges and vertical rules so multi-line outputs stay visually bound.
4. **Glanceability.** Table headers are distinctly banded and ruled; status always combines a glyph with colour (`●` ok, `✗` error, `◇` subagent, `✓`/`✗` in receipts).
5. **Progressive disclosure.** Long tables (>12 rows) and tool/command outputs fold with an explicit footer (`… +N more rows/lines · click / ctrl+o to expand`) and expand per block on click or globally via `ctrl+o`.
6. **Copy-first.** Selecting and copying tables, code blocks, user cards, or tool outputs strips UI gutters and box-drawing borders to produce clean, pasteable text.
7. **Terminal realities.** Monospace grid, Thai/Chinese/emoji/SARA AM width safety (`termSafe` + `fitWidth`), readable at 80 columns (and graceful down to 40 columns), and legible in 16-colour / `NO_COLOR` terminals via glyphs, weight, rules, and alignment.

## Semantic Style Tokens (`internal/ui/styles.go`)

| Token | Role | Contrast target (vs canvas/surface) |
|---|---|---|
| `sContent` | Primary prose, user prompts, command summaries | ≥ 7.0:1 |
| `sLabel` | Secondary labels, context lines, info notices, sidebar keys | ≥ 4.5:1 |
| `sMeta` | Metadata: timestamps, durations, hints, counts, parent dir paths | ≥ 3.5:1 |
| `sRule` | Hairline dividers, resting box borders, body left rules | structural |
| `sRuleStrong` | Table header rule (`━`), turn receipt rules, emphasis breaks | structural |
| `sTableHeader` | Bold header text on elevated `SurfaceHi` band | ≥ 7.0:1 |
| `sTableCell` | Primary table cell text | ≥ 7.0:1 |
| `sTableNum` | Right-aligned numeric table cell text | ≥ 7.0:1 |
| `sResultBody` | Normal tool and `!command` output body | ≥ 7.0:1 |
| `sErrorBody` | Failed tool, error block, and error output body | ≥ 4.5:1 |
| `sCodeBlock` | Fenced code block surface container (`Surface`) | ≥ 7.0:1 |

## Components

### Tables (`internal/ui/table.go`)
- **Wide layout** (`width >= 70 && cols <= 5`): rounded outer frame (`╭─┬─╮`, `╰─┴─╯`) in `sRule`, bold + `SurfaceHi`-tinted header band separated by a strong rule (`┣━╋━┫` in `sRuleStrong`), `sTableCell` body cells, right-aligned numeric columns (explicit `---:` or auto-detected numeric values in `sTableNum`), consistent empty-cell placeholder (`—` in `sMeta`).
- **Row rhythm**: subtle row separators (`├─┼─┤` in `sRule`) when any cell spans multiple lines or the table has more than 8 data rows.
- **Column widths**: natural widths fitted within the available width by shrinking the widest flexible column down to a readable minimum before wrapping.
- **Narrow fallback** (`width < 70 || cols > 5`): stacked key-value records (`── 1 ──` followed by aligned `Header  Value` rows) so narrow terminals never crush columns into unreadable 3-char strips.
- **Folding**: tables with more than 12 data rows fold to 12 rows with `… +N more rows · click / ctrl+o to expand` below the table; clicking the block or pressing `ctrl+o` expands/collapses it.
- **Copyability**: selecting a rendered box table strips box-drawing chrome and copies a clean Markdown pipe table (`| col | col |`).

### Tool Results & Command Output (`internal/ui/render.go`, `internal/ui/tools_cmds.go`)
- **Header**: `● Bash  go test ./...  ✓ 2.1s` (status glyph + semantic colour, bold tool name, double-space gap, primary-contrast summary, trailing status glyph/pill and duration in `sMeta`). Errors use `✗` + `failed` pill + `sErrorBody`.
- **Body**: consistent vertical rule (`  │ `) on every line of output (instead of a single `⎿` + indent). Normal output uses `sResultBody`; failed output uses `sErrorBody` (first line bold).
- **Folding**: outputs truncate at 12 lines (60 when expanded) with `… +N more lines · click / ctrl+o to expand`.
- **Unified output**: `!command` output renders with the same header + `│` body slab + folding as `Bash`; MCP and slash command panels share the `  │ ` gutter; nested subagent calls indent cleanly with their own `│` rule; approval prompts reuse the visible diff above instead of duplicating it.

### Markdown Typography & Turn Rhythm (`internal/ui/render.go`)
- **Headings**: H1 bold + underline in `Accent`; H2 bold uppercase in `Accent2` (no `##` prefix); H3 bold in `Text`; H4–H6 bold in `Dim`.
- **Blockquotes**: `▎ ` left rule with upright `sLabel` (`Dim`) text — no dim italic.
- **Code blocks**: subtle `Surface` background with `▎ ` left rule and syntax highlighting.
- **Inline code**: `Accent` foreground on `SurfaceHi` tint for clear figure-ground contrast without clutter.
- **Links**: `Accent` + underline, wrapped in OSC 8 hyperlinks so raw URLs stay hidden.
- **User card**: `Surface` background, crisp `┃` left bar in `Accent`, and horizontal padding.
- **Turn receipt**: `── ✓ Worked for 2.1s · 3 tools · 1.2k in / 180 out ──` with `sRuleStrong` rules, bold green `✓`, and legible metrics.

### Diffs (`internal/ui/render.go`)
- Unified diffs show right-aligned line numbers in `sMeta`, highlighted `@@` hunk headers in `Accent2` on `SurfaceHi`, readable context lines in `sLabel`, and high-contrast add/del bands (`DiffAdd`/`DiffAddHi`, `DiffDel`/`DiffDelHi`).
- Paired inline diffs highlight the exact differing span while preserving copy cleanliness.

## Acceptance Criteria

1. All 7 themes (`teal`, `minimal`, `tokyo-night`, `catppuccin`, `gruvbox`, `high-contrast`, `light`) pass automated WCAG contrast tests for semantic tokens.
2. `NO_COLOR` / 16-colour rendering preserves hierarchy through glyphs, weight, rules, and alignment.
3. Every frame across 40–200 columns with Thai, Chinese, emoji, and SARA AM matches exact window height and width with no raw SARA AM reaching the screen.
4. Tables fold past 12 rows, fall back to stacked key-value rows when narrow or >5 columns, and copy cleanly without box-drawing borders.
5. Tool results, `!command` output, MCP panels, and nested subagent output share one coherent `│` body slab and truncation footer.
6. Render benchmarks (`LongSession`, `Keystroke`, `CursorMove`, `ScrollWheel`) stay within +15% of baseline.
