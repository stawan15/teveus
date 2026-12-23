# Design v3 — Quiet Signal (readability-first refinement)

## Why v3
v0.41.0 (*Signal Ledger*) made teveus recognisable, but the working screen is
still tiring to read. The v2 identity is carried by **chrome stacked on chrome**:
a two-line masthead, a dense 30-column left index, `[01]`/`[S1·T01]`/`[OK]`
brackets everywhere, ledger numbers on every turn and tool, a spine `│` beside
prose, bright accent colour on every inline-code span, and small dim metadata
competing with the reply. The result feels like a monitoring dashboard wrapped
around a chat, not a calm place to read an answer.

A good reference is OpenCode's working screen: **the shell is quiet and the
content is vivid.** Neutral, legible chrome; body text and code carry the
attention; colour appears for state, links and syntax — not on every label.
We should borrow that principle without copying OpenCode's branding, layout or
motion.

## North star
**Quiet shell, clear answer.** In one glance the eye should land on the user's
prompt and the assistant's prose. Chrome should be legible when looked for, not
louder than the content. Keep teveus' identity through its plain `teveus`
wordmark, Ink & Signal palette, optional `ctrl+b` rail and copy-first
tables/tools — remove the ledger ornament and decorative symbols that hurt
reading. This is a clean, CLI-feeling shell: plain ASCII punctuation, no
cluttered glyphs. When in doubt, delete chrome rather than add it; removals
are welcome and should be committed with the changes.

## What is hurting readability today
1. **Bracket/noise fatigue.** `[S1·T01]`, `[API]`, `[AUTOPILOT]`, `[01]`,
   `[OK]`, `[TABLE 01] DATA`, `[ctrl+k] palette` repeat across every frame.
   Square brackets read as code/checkboxes and make every label look important.
2. **The left rail is a compressed dashboard.** 30 columns hold numbers,
   truncation (`opencode/deepse…`, `Bash cd /Users/…`), numbered section
   headings and an activity log that duplicates the transcript. Values are
   clipped and metadata is dim.
3. **Colour is spread over prose.** H2 headings are uppercase ice blue, inline
   code is bright ice blue on a chip, links are accent — a technical reply with
   many inline code spans turns into blue confetti. Colour should concentrate
   in code blocks, links, state and the cursor.
4. **Dense vertical rhythm.** Markdown block margins are zeroed, headings run
   straight into paragraphs, and tool/turn blocks touch each other. There is no
   breathing room between ideas.
5. **Ledger ornament sits on the reading surface.** `◆ 01 AI`, `│` spines,
   `▸ OP 01`, `T01 · OP 02` receipts and `[TABLE 01] DATA` are identity from
   v2, but they compete with the words on every line.
6. **The composer is a boxed form.** A full sharp box with mode tag in the top
   rule and shortcut tags in the bottom rule is heavy for the element used most.
7. **Wide screens leave dead space while the rail crowds the left.** At 160
   columns the 30-column rail squeezes the canvas, while the 108-column measure
   sits left and leaves a large empty right margin.

## Target rules

### 1. Palette & contrast — legible metadata, calm colour
Keep `signal` as the default but tighten the roles:
- Canvas `#0B0C0E`, Surface `#15171B`, SurfaceHi `#20242A`, Border `#3A404A`.
- Text `#F2EEE6` (primary), Dim `#CFC8BC` (labels ≥ 9:1), Faint `#A39C90`
  (metadata ≥ 6:1 — no more 3.5:1 metadata).
- One accent for interaction/state: copper `#FF9A52`; ice `#8BD3FF` is a
  secondary signal for links/selection. Never use an accent as the default
  colour for inline code or headings on every line.
- Add markdown/syntax roles separate from chrome:
  - H1/H2/H3: bold **Text** (H1 may use copper), preserve the author's case —
    **no `Upper` conversion**.
  - Inline code: warm Yellow text with no background chip (CLI-like, no box confetti).
  - Links: Accent with underline; only links get accent in prose.
  - Code blocks: syntax colour belongs here — keyword Blue, function Accent,
    string Green, number Yellow, type Accent2, comment Faint, on Surface.
- All themes still pass contrast tests with the higher metadata targets
  (update `contrast_test.go`, including the actual table-header mix).
- `NO_COLOR` / 16-colour still keeps hierarchy through weight, glyphs and
  simple rules — not bracket labels.

### 2. Header & rail — remove duplication
- **Header: one clean line** at full width:
  `teveus  ~/teveus · main                                              auto · effort high · deepseek-v4.1-flash`
  - Keep only one mode signal (plain coloured word, no brackets), path/branch
    on the left, model/effort on the right.
  - Drop `[S1·T01]`, `[API]` and the second telemetry line from the masthead;
    context/usage lives in the rail/status strip only. Collapse to a single
    compact line for width < 60.
  - A single hairline rule separates header from the body.
- **Left rail is slim, quiet and responsive**: 26 columns, auto-shown at
  ≥140 columns and automatically hidden in narrower or tiling windows; `ctrl+b`
  toggles the `hideSidebar` preference (at narrow widths it explains the
  breakpoint). The full-width canvas and header/status carry the essentials
  when it is closed. When open, no `INDEX` masthead, no `[01]` prefixes. Show
  only the useful groups:
  - `Session` — mode, effort, cost, tokens/cache (full values, no clipped
    model name)
  - `Usage` — context gauge + cache hit with readable labels
  - `Files` / `Plan` — only when present
  - Remove `Activity` (the transcript already shows tool calls).
  - Section names are muted title case, not `[NN] UPPERCASE`. Values use
    `sLabel`/`sContent` contrast, not faint metadata.
- **Main canvas uses the full screen**: full-width reading column
  (`paneW - 2×padding`, padding 2, 1 below 60 cols, 0 below 24 cols) with no
  fixed 100-column cap or centered floating island. Header, transcript blocks,
  composer, popups, approvals and status strip share the same edges; resizing
  or tiling between wide/medium/narrow breakpoints reflows cleanly.

### 3. Transcript — reading first
- **Drop the ledger ceremony from prose**:
  - No `◆ 01 AI`, no `│` spine on assistant prose, no `OP NN` numbers, no
    `T01 · OP 02` receipt prefixes, no `[TABLE NN] DATA` label.
  - User turn: plain `> ` prompt + full-width Surface band, no `01 YOU` badge or bar.
  - Assistant prose: plain rendered markdown at full reading width.
  - Tools: compact quiet header (`Bash  go test ./...  ok 2.1s`, failed
    `failed`, running `running`) + existing `│` output bay and folding footer.
  - Turn receipt: one quiet line (`ok  2.9s · 2 tools · 1.2k in / 180 out · 63%
    cached`, `ok` + semantic colour only for status), no ledger rule numbers.
- **Markdown rhythm**:
  - Blank line before/after headings, fenced code blocks and tables; blank
    line between block types; keep list wrapping gap but avoid bullet walls.
  - H2 keeps sentence case and bold weight; H3 bold; H1 bold with a short
    copper rule or underline. No all-caps headings.
  - Code blocks: flush-left Surface band, clear syntax colours, no decorative side bar; blockquotes use a plain `> ` prefix.
  - Tables keep v0.40.0 Table v2 behaviour/folding/copy; header band tint is
    limited so contrast stays ≥ 7:1 for every theme.
  - Inline code uses warm Yellow text without a background chip; links use Accent underline.
  - No decorative glyph set: plain ASCII prompt `>`, text statuses (`ok`, `failed`, `running`), ASCII spinner/gauge (`#`, `.`), no `▚`, `❯`, `▌`, `▸`, `◇`, `↳`, `✓`, `✗`, `↑`/`↓` or `▰`/`▱` chrome; structural rules/tables stay minimal.
- **Copy-first stays true**: simpler chrome means cleaner copied text; keep
  existing copy tests and update regexes/tests for the removed ledger glyphs.

### 4. Command surfaces — quiet composer and popups
- **Composer: plain CLI line.** A single `> ` prompt directly on the terminal
  canvas aligned to the reading column — no box, border or background band;
  placeholder in readable Label contrast. Mode and shortcuts live in the
  status strip / a single quiet hint line; no `[MODE]` tag cut into a rule.
- **Status strip**: `ready · auto` + state on the left; concise plain key hints
  on the right (`ctrl+k palette · ? help`), no brackets, no filled pills.
- **Popups/palette**: keep sharp frame, remove `[01]` row indexes and bracketed
  key/status tags; selected row uses a soft SurfaceHi band + bold marker, not a
  full inverse accent block; search bar plain; footer hints plain.
- **Permissions**: `Approval · Bash · run tests` (semantic yellow, no bracket
  header), exact diff / command bay unchanged, `y allow once` / `a always` /
  `n deny` plain key tokens; keep current safety wording and keyboard flow.
- **Welcome**: compact centered boot sheet: plain `teveus`, one-line tagline,
  workspace/engine rows without bracket or decorative glyphs, `> ` prompt hint;
  no boxed dashboard.

### 6. Only two modes — plan and auto
Simplify the permission modes to exactly two user-facing choices:
- **plan** — read-only; the agent reads, reasons and presents a plan, making no
  edits or commands.
- **auto** — every tool runs without asking (the former autopilot).
- **Default: `auto`.** `shift+tab` toggles `plan` ↔ `auto` (no ask-first or
  auto-edit stops in the cycle).
- Remove `default` (ask first), `acceptEdits` (auto-edit), and legacy
  `bypassPermissions` / `dontAsk` from the mode list, picker, header/rail tags,
  help text, CLI `-mode` help and README. Normalise legacy CLI/remembered mode
  names to `auto` so existing sessions keep starting.
- Keep only two plain labels: `PLAN` (ice blue) and `AUTO` (copper/yellow
  accent), no brackets. Engine permission logic keeps independent safety
  guards: plan denies non-read-only tools; auto approves tools except deny
  rules, hooks and credential-store prompts.

### 7. What we borrow from OpenCode (and what we don't)
- Borrow: quiet neutral chrome, one clear reading column, brighter metadata,
  content-first contrast, colour reserved for links/state/syntax, simple
  prompt with a left accent bar, fewer persistent chrome rows.
- Don't copy: OpenCode branding, its exact palette/layout, glow/pulse/shimmer
  animation, multi-tab tab-strip or plugin features. Keep teveus' own mark,
  Ink & Signal warmth, left rail when there is room, and no-slop rules
  (no gradients, emoji, glow, glass).

## Task plan
### Phase 0 — Spec & baselines
- [x] Lock this doc as `docs/design-v3.md`; note v2 as previous identity.
- [x] Add screenshot fixture at **160×45** (the reported case: long technical
      reply with headings, inline code, list, code block, tool output and the
      rail visible) alongside 120/88/60/40 goldens.
- [x] Add colour-token tests for markdown roles and code syntax tokens (goldens
      are ANSI-stripped and cannot catch colour overload).

### Phase 1 — Tokens & palette
- [x] Update `signal` palette and metadata contrast targets (Dim ≥ 9, Faint
      ≥ 6); update `contrast_test.go` actual pairs and all 8 themes.
- [x] Add/route markdown roles: headings bold Text (H1 copper), inline code
      Text/SurfaceHi, links Accent, code-block syntax palette.
- [x] Rework style helpers: remove bracket wrappers from `pill`/`chip`/
      `softPill`/`keycap`/`hints`; plain coloured mode indicators; readable
      hint separators.

### Phase 2 — Layout & rail
- [x] Single-line header with brand/path/branch/mode/model; drop
      `[S#·T##]`, `[API]`, telemetry line; responsive compact header.
- [x] Responsive 26-col rail auto-shows at ≥140 columns and hides in
      narrower/tiling windows; `ctrl+b` toggles `hideSidebar`; simplified
      groups (no Index heading, no Activity, no numbering, no clipping, higher
      contrast).
- [x] Full-width reading column (`paneW - 2×padding`) shared by transcript,
      composer, popups, approvals and status strip; reflows at every resize /
      tiling breakpoint with no fixed narrow cap.

### Phase 3 — Transcript typography
- [x] Remove ledger turn/op/table/receipt ornament; user surface band, plain
      assistant markdown, quiet tool headers + `│` bay + folding.
- [x] Markdown spacing pass (blank lines around blocks/headings/code/tables),
      sentence-case headings, calmer inline code/links.
- [x] Update selection/copy cleanup and tests for the simplified chrome; keep
      table pipe copy and tool-output cleanup.

### Phase 4 — Composer, status, popups, welcome
- [x] Composer with left accent bar / single rule; move mode + hints to
      status strip; brighter placeholder.
- [x] Status strip plain hints/separators; remove bracket tags.
- [x] Palette/picker/permission/welcome restyle per rules above; keyboard flow
      and safety wording unchanged.
- [x] Reduce permissions to `plan` + `auto` only (default `auto`); remove
      ask-first/auto-edit mode branches from UI/CLI/docs, normalise legacy mode
      values, and update mode picker/cycle/labels/tests. Commit the removals
      (ledger ornament, bracket chrome, extra modes) together with v3.

### Phase 5 — Verification & docs
- [x] Refresh design-v3 goldens, screenshots and `docs/demo.gif`.
- [x] `go vet ./...`, `go test ./...`, `go test -race ./...`, gofmt,
      staticcheck, govulncheck; widths 40–200 with Thai/emoji/SARA; NO_COLOR;
      benchmarks within +15%.
- [x] Update `docs/design.md`/v2 notes, README if theme list changes,
      CHANGELOG Unreleased `Changed` entry; manual before/after screenshot
      comparison against OpenCode reference.

## Acceptance criteria
1. The 160×45 screenshot fixture reads top-down in one pass: prose is the
   brightest/clearest element; chrome never competes; no text in the rail or
   header is clipped or below the metadata contrast target.
2. No bracket-tag chrome or decorative glyphs on screen: no `[S#·T##]`, `[API]`,
   `[NN]`, `[OK]/[ERR]/[RUN]`, `[TABLE NN]`, `[key]` hints, `▚`, `❯`, `▌`,
   `▸`, `◇`, `↳`, `✓`, `✗`, `↑`/`↓`, `▰`/`▱`; header is one line; prompt is `> `.
3. Assistant prose has no ledger numbers/spine; H2 preserves sentence case;
   inline code is plain warm-yellow text with no background chip; links are the
   only accent in prose; tool statuses are plain words (`ok`/`failed`).
4. Vertical rhythm has visible breathing room around headings, code blocks,
   tables and turns; the full-width layout uses the terminal space with outer
   padding and adapts cleanly to narrow/tiling windows.
5. Every v0.40/v0.41 guarantee still holds: readable tables with fold/copy,
   tool result bays and fold footers, contrast across all 8 themes, NO_COLOR,
   40–200 cols Thai/Chinese/emoji/SARA AM, clean copy selection, benchmarks
   within +15%.
6. Only `plan` and `auto` are selectable; `auto` is the default; `shift+tab`
   toggles between them; `-mode` help, README and picker expose no other
   modes; legacy names normalise to `auto`.
7. No engine/backend/API changes beyond the permission-mode simplification,
   and no new settings beyond the existing defaults.

## Non-goals
- No feature work, no engine changes, no new onboarding/guidance, no motion
  beyond spinner/cursor, no glow/gradients/emoji, no copying OpenCode artwork.
