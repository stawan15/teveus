# Design v2 — Signal Ledger (previous identity)

> **Note:** Superseded by [design-v3.md](design-v3.md) (*Quiet Signal*), which keeps the `▚` mark and Ink & Signal palette while removing bracket/ledger chrome for calmer readability.

## Why v2
v0.40.0 made the TUI clean, legible and terminal-native, but still **generic**: a quiet editorial transcript with thin rules, a right-hand text sidebar and a teal/violet accent that looks like many other AI terminals. The identity lives mostly in the welcome screen; during real work the interface could be any chat TUI.

v2 should be **unmistakably teveus** at every moment of work: recognisable within one screenshot, without gradients, emoji, glass, neon glow or card-everything.

## North star
**Terminal-native mission ledger.** Every conversation is a numbered operation log; every tool call is an `op`; the side panel is an instrument rail; the header is a masthead. The feel is a precision terminal recorder, not a chat app.

## Signature elements

### 1. Palette — Ink & Signal
New default theme `signal` (keep existing themes selectable, including `teal`):
- Ink canvas: `#0B0C0E`; surfaces `#15171B` / `#23262D`; rules `#3B404A`
- Warm paper text: `#F0EBE1`; secondary `#B6AFA3`; metadata `#858078`
- Primary signal: copper `#FF9A52`; secondary signal: ice `#8BD3FF`
- Semantics: success `#7ED9A0`, error `#FF6B6B`, warning `#F4C56A`, info `#7FB8FF`
- Diff bands: warm copper-tinted add, cool red-tinted delete — not green/red neon.
- No purple/teal AI gradient. One copper signal + one ice secondary; semantic colours only for state.
- All text-content pairs must meet the contrast targets in `docs/design.md`; dark and light themes both tested.

### 2. Masthead (always visible)
Two-line header instead of one thin line:
```
▚ TEVEUS  [S1·T03]  [API]  [AUTO-EDIT]              effort·high  gpt-5.4
  ~/project  ⎇ main   ctx ▰▰▰▰▱▱ 42%   ↑1.2k ↓180    ? help
```
- Signature `▚` glyph + wordmark lockup; session/turn counter `[S1·T03]` gives the “ledger” identity.
- Bracketed uppercase labels `[ASK]`, `[PLAN]`, `[AUTO-EDIT]`, `[AUTOPILOT]` instead of pills.
- Second line is the workspace/telemetry strip: path, branch, segmented context gauge, live tokens, help hint.
- Keep the old single-line header only when height < 14 or width < 60.

### 3. Left Index Rail (replaces right sidebar)
A 28–30 column rail on the **left**; collapses below 110 columns:
```
▚ INDEX
[01] SESSION
  model   gpt-5.4
  mode    [ASK]
  effort  high
[02] AGENTS
  ◇ ...
[03] FILES
  M src/app.go  +12 −4
[04] PLAN
  ▰▰▰▱▱ 3/5
[05] USAGE
  ctx  ▰▰▰▰▱ 42%
  hit  ▰▰▰▱▱ 63%
[06] ACTIVITY
  ● Bash  go test  [OK] 2.1s
```
- Section titles are numbered `[01]…[06]`; rules separate sections; values align in two fixed columns.
- Bars use half-block/segment cells with end caps; text labels stay primary/secondary contrast.
- This flips the silhouette of the app (left rail vs current right rail) — a deliberate v2 signature.

### 4. Transcript as a numbered ledger
- **Turn spine:** every user turn opens with `▌ 01 YOU` on a copper-accent band; assistant turns answer under `◆ 01 AI`; a thin numbered spine `│` continues down the turn. Numbers reset per session or increment globally (`T01`, `T02`) — choose one and keep it consistent.
- **User command:** `❯` prompt marker + full-width warm surface strip, not a plain rounded card.
- **Assistant prose:** clean markdown, but turn identity in the left spine; headings keep current H1/H2/H3 hierarchy; code/tables reuse the v0.40.0 readability fixes.
- **Tool operation:** `op` line like
  ```
  ▸ OP 02  Bash   go test ./...          [OK]  2.1s
  │ ok  pkg/a
  │ ok  pkg/b
  ```
  running `[RUN]` (copper spinner), failed `[ERR]` (red), with duration and truncation footer. No `●` generic dots; use the ledger vocabulary.
- **Datasheets (tables):** keep Table v2 banded header/row rules/numeric alignment, restyle header band in copper-tinted ink and label above as `DATA` or numbered `[TABLE 01]`. Long tables fold at 12 rows (click / `ctrl+o`); narrow fallback stays stacked key/value records.
- **Turn receipt:** `── OP 03 · ✓ 2.1s · 3 tools · 1.2k in / 180 out ──`, using ledger numbering.
- Selection/copy must strip all ledger chrome (`▌`, `◆`, `▸`, `│`, `[OK]`, turn indices) and copy clean prose/tables/code/output.

### 5. Command deck (composer + popups)
- Composer: copper `❯` marker, top rule with mode label `[ASK]`, input body; queue items numbered `↳ 02 ...`.
- Pickers/palette/popups become a **command deck**: square/sharp rules (minimal rounded), rows indexed `[01]`, selected row inverse copper band with dark ink text, shortcut strip at bottom in `[key] label` syntax.
- Permissions: strong header `[APPROVAL] Bash · go test ./...` + diff/result bay; `y`/`n` kept. Keep the current safety wording and compact layout.
- Status/telemetry strip: segments separated by `│`; busy state uses copper spinner; disconnected state shows `[OFFLINE] /login`.

### 6. Welcome / startup
Replace the quiet centered editorial welcome with a **boot sheet**:
```
▚ TEVEUS  /  terminal coding instrument              v0.41.0
──────────────────────────────────────────────────────────────
  workspace  ~/project        branch  ⎇ main
  engine     API · not connected              [ /login ]
  mode       [ASK]            keys     ? help  ctrl+k palette
──────────────────────────────────────────────────────────────
  ❯ type a request, @ file, / command, ! shell
```
No starter grid, no gradient title; the wordmark and ledger rules carry identity.

### 7. Motion & anti-slop rules
- No gradients, glow, shimmer, emoji, floating rounded cards, glass, or decorative ASCII art.
- Only motion: spinner frames for busy/running and cursor blink; respect reduce-motion (static glyphs).
- No box around every block: use rules/spines and surface bands; boxes reserved for interactive overlays and datasheets.
- Signature comes from the repeated **masthead + numbered ledger + left index rail + copper/ice palette**, not from ornament.

## TUI laws / constraints
- **Readability first:** primary content = warm paper; metadata only dim. Contrast checks extend `contrast_test.go` to the `signal` palette.
- **Glanceability:** turn/op indices, statuses as `[OK]/[ERR]/[RUN]` + glyph + colour, never colour alone.
- **Progressive disclosure:** keep table/tool folding and long-output footer; no loss of v0.40.0 table/copy guarantees.
- **Copy-first:** selection extracts clean content; ledger glyphs/indices are display-only.
- **Terminal realities:** 40–200 columns, Thai/Chinese/emoji/SARA AM width safety, `NO_COLOR`/16-colour fallback via glyphs/weight/rules; 60 fps; no render benchmark regression >15%.
- **No engine changes:** UI-only redesign; `internal/agent`/backend untouched.

## Task plan
### Phase 0 — Spec & baselines
- [x] Lock this doc as `docs/design-v2.md`; update `docs/design.md` or mark v1 as legacy reference.
- [x] Add v2 golden fixtures at 120/88/60/40 cols: user turn + assistant markdown + tool op + datasheet + error + approval + welcome + palette.
- [x] Add palette/contrast tests for `signal` (with the existing `light` theme also covered).

### Phase 1 — Theme & tokens
- [x] Add `Theme` `signal` as default first theme; map semantic tokens (content/label/meta/rule/accent/ops/datasheet/status); keep existing themes selectable.
- [x] Update `styles.go` helpers: segmented gauge (`▰▰▱`), bracketed tag (`[OK]`), ledger glyph set; remove/retire default teal assumptions in tests.
- [x] Ensure `NO_COLOR` and 16-colour profiles keep hierarchy through brackets/glyphs/rules.

### Phase 2 — Layout & identity
- [x] Two-line masthead (`header()`/`headerRule()`): wordmark + `[S#·T##]` + mode/model/effort; workspace strip with branch/context/tokens.
- [x] Move sidebar to **Left Index Rail** with numbered `[01]…[06]` sections; responsive hide <110 cols; update `sidebar` cache keys.
- [x] New boot-sheet welcome; remove legacy welcome remnants; update `view.go` layout constants and screen tests.
- [x] Status strip segmented; disconnected/busy/approval states in ledger vocabulary.

### Phase 3 — Transcript ledger
- [x] Turn numbering in `Model` (per-session `turnSeq`), pass into block rendering; render `▌ 01 YOU` / `◆ 01 AI` / `▸ OP 02`.
- [x] Tool ops: `[OK]/[ERR]/[RUN]` tags + duration + `│` result bay; adapt `render.go` tool/toolBody; keep folding footers.
- [x] Datasheets: restyle Table v2 header/band/rules for `signal`; keep numeric alignment, narrow stacked fallback, 12-row fold, clean pipe copy.
- [x] Receipts: ledger rule with turn/op number; diff line numbers/hunk bands tuned for new palette.
- [x] Selection: strip `▌/◆/▸/│/[OK]/[ERR]/[RUN]/turn index` on copy; extend selection tests for all block kinds and stacked tables.

### Phase 4 — Command deck
- [x] Composer styling: `❯` marker, mode tag on top rule, numbered queue rows.
- [x] Popup/picker/palette restyle: indexed rows, inverse copper selection band, `[key]` hint strip; permissions `[APPROVAL]` header; keep keyboard flow unchanged.
- [x] Help/onboarding/settings previews reflect v2; no new settings.

### Phase 5 — Verification & docs
- [x] Update golden snapshots + regenerate demo GIF/screenshots (`docs/record.sh`).
- [x] `go vet ./...`, `go test ./...`; screen tests 40–200 cols with Thai/emoji/SARA; `NO_COLOR` test; benchmark within +15%.
- [x] Update README/docs/design.md? -> design-v2; CHANGELOG Unreleased `Changed` entry.
- [ ] Before/after comparison screenshots for review; check copy-paste transcript manually.

## Acceptance criteria
1. A screenshot at 120 cols clearly reads as **teveus v2** (masthead ledger + left index rail + copper/ice ink) and not as the v1 chat TUI.
2. Every v0.40.0 readability guarantee still holds: tables glanceable/folded/copyable, tool output readable/folded, contrast targets pass, 40–200 cols no overflow.
3. Selection/copy returns clean user text, markdown prose, pipe tables, code, and tool output without ledgers/gutters/tags.
4. All 8 themes remain selectable; `signal` is default and passes contrast; `NO_COLOR` readable via glyphs/rules.
5. No engine/backend/API changes; `go vet ./...` and `go test ./...` pass; render benchmarks within +15%.
