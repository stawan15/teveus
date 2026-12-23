# Changelog

What changed in each version of teveus. The newest version is at the top.
The format follows [Keep a Changelog](https://keepachangelog.com), and versions follow [Semantic Versioning](https://semver.org).

## [Unreleased]

## [0.42.2] - 2026-12-23

### Changed

- Layout now uses the full terminal width like a responsive app shell: the slim 26-column rail auto-appears at 140+ columns, the reading column fills the main pane with consistent outer padding instead of a centered narrow island, and header, transcript blocks, composer and status share the same edges so wide screens are used fully while resizing and tiling windows reflow cleanly (rail auto-hides below 140 columns; `ctrl+b` toggles `hideSidebar`). Inline code is now plain warm-yellow text with no background chip, the composer is a plain `> ` line with no box, and decorative glyphs were replaced with plain ASCII text/punctuation (`ok`/`failed`, ASCII spinner/gauge) for a calmer, readable CLI feel.

## [0.42.1] - 2026-12-23

### Fixed

- Tool paths in headers and the touched-files rail now use forward slashes on Windows, matching the cross-platform display used by snapshots and copy.

## [0.42.0] - 2026-12-23

### Changed

- Refined the terminal UI to **Quiet Signal** (`docs/design-v3.md`) for calmer readability: single-line header (`▚ TEVEUS`, path/branch, plain coloured mode word, effort, model) with no `[S#·T##]` or `[API]` tags; slimmer 26-column left rail hidden by default at every width and toggled with `ctrl+b`, with muted title-case sections (`Session`, `Usage`, `Agents`, `Files`, `Plan`), full unclipped model names, higher contrast metadata, and no `INDEX` header or `Activity` log; centered ≤100-column reading column aligning transcript, composer, popups, approvals, and status strip; prose without ledger spines or turn numbers, sentence-case bold H2/H3 headings, subtle `SurfaceHi` inline code (accent reserved for links, state, and syntax), blank-line rhythm around code blocks and tables, quiet `▸ Tool  summary  ✓ 2.1s` / `✗ failed` headers, and one-line `✓` turn receipts; frameless left-bar composer on a seamless `Surface` band; plain `·`-separated status hints and unbracketed palette/approval chrome; simplified permission modes to `auto` (default) and `plan` only (`shift+tab` toggles between them; legacy mode names normalise to `auto`).

## [0.41.0] - 2026-12-22

### Changed

- Introduced the **Signal Ledger** v2 visual identity (`docs/design-v2.md`): new default `signal` (Ink & Signal) theme with warm paper text, copper primary signal, ice secondary signal, and copper/red diff bands (all 8 themes remain selectable, including `teal`); two-line masthead showing `[S#·T##]`, bracketed mode tags, branch, segmented context gauge (`▰▰▱`), and live tokens; numbered Left Index Rail (`[01] SESSION` … `[06] ACTIVITY`, collapsible below 110 columns); numbered ledger transcript (`▌ 01 YOU`, `◆ 01 AI` with `│` spine, `▸ OP 02 … [OK]/[ERR]/[RUN]`, `[TABLE 01] DATA` copper-banded datasheets, and ledger turn receipts) with clean chrome-free copy; command-deck sharp frames with indexed `[01]` rows, inverse copper selection, `❯` composer prompt, numbered queue (`↳ 01`), `[APPROVAL]` deck, segmented `│` status strip, and boot-sheet welcome screen.

## [0.40.0] - 2026-12-22

### Fixed

- Subagents now receive `AGENTS.md` project instructions and each conversation has its own read-tracking state, so a subagent's read no longer satisfies the main conversation's read-before-edit requirement.
- `BashOutput` and `KillShell` are now registered tools and `Bash` exposes `run_in_background` in its schema.
- Auto-compaction triggers later (92% of the context window), asks for exact paths, commands, outputs and test results to be preserved, and now works for Anthropic models by recording a 200k context window; undo checkpoints are kept across compaction.
- WebFetch ignores proxy environment variables so the dial-time local-network check cannot be bypassed through a proxy, and writing `*.pub` files inside `.ssh` is refused while reading them remains allowed.
- MCP toggling a project server stores the choice locally in `mcp-disabled.json` instead of editing `.mcp.json` (approval hash stays valid), user config now consistently wins over project config at startup and reconnect, server-declared `readOnlyHint` is ignored for permission checks, and OAuth callbacks validate the `state` value.

### Changed

- Refreshed the terminal UI typography and hierarchy: tables now show a banded header with a bold rule, right-aligned numbers, row separators for multiline or long tables, stacked key-value layouts on narrow terminals or wide column counts, folding past 12 rows (expand on click or `ctrl+o`), and clean pipe-table copy. Tool and `!command` results share a consistent `│` left rule with full-contrast output, status glyphs, durations, and error styling; markdown adds left-ruled code blocks and blockquotes, underlined H1/links, clearer turn receipts, and line-numbered unified diffs. Light-theme contrast and semantic colour tokens are verified across all seven themes (`docs/design.md`).
- Model lists are cached in `models.json` and shown immediately on startup while being refreshed in the background.
- Startup side effects (file indexing, session pruning, update check, branch and skill scanning) wait until folder trust is accepted.

### Removed

- Removed the legacy external CLI engines, along with their notices, CLI login flows, engine switching, and related settings. teveus now runs only on provider APIs with your own keys.
- Removed `/scrub` (saved conversations are redacted as they are written) and the reduce-motion setting/shimmer status animation (status text is now static).
- Removed `/commit`, `/init`, and `/export` helpers (use git and the model directly; `/diff` and `/copy` remain).
- Removed the AI commit-credit toggle (Settings → "Credit AI in commits" and its `attribution` setting) and the built-in no-credit prompt rule.
- Removed guidance levels (guided/standard/pro), the `/setup` command and the multi-step onboarding flow, and the welcome-screen starter prompts plus project stack detection; on first launch the welcome screen points straight to `/login`.
- Removed worktree sessions (`/worktree`), the subagent model picker (`/subagent` and the `subagentModel` setting; `Task` subagents now always use the main model), OpenCode Go plan quota polling and the sidebar QUOTA section, and the frame-rate slider (`/fps`, `frameRate` setting; the renderer now runs at a fixed 60 fps).
- Removed the phone web UI (`/phone`, `-phone`, Settings → Phone page, its server, token file, multi-window handles, and related docs).
- Removed all token-saving features: `/concise`, `/lean`, `/saver`, `/minimal`, `/trim`, the `-full` flag, sidebar SAVERS section, tool-result pruning, and unchanged-Read deduplication. Tool results and file reads are now always sent in full; `/compact` and overflow auto-compaction remain for context safety.

## [0.39.6] - 2026-12-03

### Changed

- In the `/mcp` list, space switches the selected server on or off in place: the list stays open, its rows and the panel behind it redraw, and the cursor stays on the same server, so several can be flipped without reopening `/mcp`.

## [0.39.5] - 2026-12-01

### Fixed

- A tool call whose arguments arrive cut off no longer ends the turn with nothing done. When a provider hits its output limit mid-call — DeepSeek does this often — the arguments were replaced with an empty object, so the tool failed with "file_path is empty" and the model retried the same way. The model is now told the call was cut off, and to send it again in smaller pieces.

## [0.39.4] - 2026-11-28

### Fixed

- Clicking any tool block now expands or collapses it immediately even when global expand (`ctrl+o`) is active, and toggling `ctrl+o` resets per-block overrides cleanly.

## [0.39.3] - 2026-11-28

### Improved

- Raised `Faint`, `Dim`, and `Border` contrast across dark themes (`teal`, `minimal`, `tokyo-night`, `catppuccin`, `gruvbox`) so borders, sidebar headers, and status hints are clearly legible.
- Increased default tool output preview from 4 to 12 lines, kept `Write` diff previews visible after completion, and extracted full `tool_call_update` content on Google Antigravity CLI (`Agy`) instead of showing only the title.

## [0.39.2] - 2026-11-28

### Added

- Google Antigravity CLI (`Agy`) now fetches 5-hour and weekly quota limits (`agy -p /usage`) in the background, showing `5h` and `7d` bars in the `QUOTA` sidebar section alongside `USAGE` (`ctx` / `hit`), plus a `/usage` command that displays a table for both Gemini and Anthropic/OpenAI model groups.

### Changed

- Compact rounded-box Markdown tables (`╭─┬─╮` / `├─┼─┤` / `╰─┴─╯`) sized to cell content with subtle borders and styled inline code/bold/links inside cells.

## [0.39.1] - 2026-11-28

### Changed

- Cleaner transcript formatting inspired by other terminal coding agents: removed left-side gutter bars (`│` and `▌`) from user prompts, blockquotes, tool output, and command output; removed chunky background boxes/padding around inline code; stopped printing raw `file://` and `http://` URLs inline next to Markdown link labels (links remain clickable via OSC 8); and softened heading styles.

### Fixed

- Fixed Google Antigravity CLI (`Agy`) turns cutting off after 60 seconds mid-work (`session/prompt` no longer uses the 60s control-call timeout), set `NumTurns` and `DurationMS` on `Agy` results so replies render as Markdown with a turn receipt instead of command output, and ensured no streamed assistant block can remain stuck in raw-text mode after a turn ends.

## [0.39.0] - 2026-11-28

### Added

- Picking a model on the Google Antigravity CLI (`Agy`) engine via `/model` now immediately opens the `/effort` slider when the model supports reasoning levels, so you can pick model and thinking effort in one smooth flow (press `Esc` to keep your current effort).
- The active reasoning effort level (e.g. `gemini-4-neon · high`) is now shown next to the model name in the header bar so it stays visible even when the sidebar rail is hidden.

### Changed

- `SetPermissionMode`, `SetModel`, and `SetEffort` on the Google Antigravity CLI (`Agy`) backend now run asynchronously off the UI thread so switching modes (`shift+tab`), models, or effort levels during an active turn never stalls the interface.

## [0.38.3] - 2026-11-28

### Changed

- Instant startup: the Google Antigravity CLI (`Agy`) engine now runs its ACP handshake asynchronously in the background so the UI paints immediately instead of blocking for seconds on launch, `main.go` skips the blocking terminal dark-background query when a theme is already configured, and `gitBranch` runs once instead of twice.

## [0.38.2] - 2026-11-28

### Fixed

- Pressing `Esc` twice on the Google Antigravity CLI (`Agy`) engine no longer freezes the UI: `session/cancel` is now sent as a non-blocking ACP JSON-RPC notification (no `id`, no reply expected) instead of a blocking request that waited forever on the UI thread.
- Pressing `Enter` now renders your sent message in the transcript immediately instead of waiting for the first streamed reply event from the backend.

## [0.38.1] - 2026-11-28

### Fixed

- Cleaned up `staticcheck` lint issues (`ST1005` error formatting on cancelled `Bash` commands and unused `clampFrame` helper) and formatting across packages so CI lint passes cleanly.

## [0.38.0] - 2026-11-28

### Added

- A new `minimal` dark theme (`/theme` or `teveus -theme minimal`) with a calmer Obsidian/Linear palette alongside the Atelier layout.
- Live `Bash` output streaming and live per-tool elapsed timers on running tool cards so long builds and tests show progress in real time.
- `/lean` now works on the Direct API engine too, omitting rarely-used tool schemas (`NotebookEdit`, `TodoWrite`, `WebFetch`, `BashOutput`, `KillShell`) immediately without restarting, and context pruning tightens automatically when token savers are enabled.

### Changed

- Faster, leaner rendering: the UI now defaults to 60 fps (with 120 fps still available via `/fps`), coalesces buffered stream events in batches, avoids rebuilding the transcript on ticks when no tools are running, caches header/sidebar lines and custom skills, and passes line slices directly through `View()` — cutting per-frame memory allocations by 38–49%.

### Fixed

- Pressing `Esc` to interrupt a long task is now reliable: the double-`Esc` window is widened to 3 seconds, a third `Esc` force-cancels immediately if a subprocess is stuck, and Unix `Bash` cancellation sets a 500ms `WaitDelay` so child processes holding stdout/stderr pipes open can no longer hang the turn.
- Drag-selecting and triple-clicking text in the transcript no longer highlights or copies the left-hand gutter bars (`│`, `┃`, `▌`) while preserving Markdown table borders and wrapped-line joining.

## [0.37.3] - 2026-11-26

### Added

- **Cross-engine conversation handoff**: switching engines mid-conversation (or after `/resume`, e.g. from legacy CLI engine or Direct API to Google Antigravity CLI to use Gemini models) now preserves the transcript on screen and automatically hands off a compact, secret-redacted conversation summary to the new model on your next prompt instead of wiping the session.
- **Live `USAGE` bars for Antigravity CLI**: the sidebar now displays your plan tier (`Google AI Pro`), live context-window utilization (`ctx` bar scaled to the model's 1M context window from ACP `usage_update`), and session cache-hit percentage (`hit` bar).

## [0.37.2] - 2026-11-26

### Fixed

- Normal **Google (Antigravity CLI)** replies no longer end with a false `✗ end turn` error: ACP's `end_turn` stop reason now maps to `success` (and `cancelled` to an interruption).

### Changed

- Moved the sidebar rail back to the right side while keeping `joinSides` padded/clamped to exact pane width so the `│` / `┼` border stays straight on Thai, emoji and badge lines.

## [0.37.1] - 2026-11-26

### Added

- **Google (Antigravity CLI)** now has full feature parity with Direct API and legacy CLI engine:
  - **Grouped `/model` picker & persistence**: reads ACP `configOptions[id="model"]` (clean base models grouped by `Gemini 4`, `Gemini`, `Anthropic`, `Orchestrator`, `OpenAI` with reasoning ranges instead of duplicated effort variants), shows the active model in the Left Rail from startup, and persists your choice in `agyModel`.
  - **Live `/effort` switching & ceilings**: switches `thought_level` live via `session/set_config_option` without restarting `agy` and displays accurate per-model effort caps on the `/effort` slider.
  - **Teveus session history (`/resume` & `/search`)**: saves redacted Antigravity transcripts to teveus's session store after each turn, replays them on `/resume`, and continues the CLI session via ACP `session/resume`.

## [0.37.0] - 2026-11-26

### Added

- **Google (Antigravity CLI)** engine (`agy acp`): run your own installed `agy` binary over its Agent Client Protocol stdio server, signed in with your Google account (teveus never sees your login and asks for confirmation once before first run). Select it from `/login`, `/engine`, `/engine antigravity` (or `/engine agy`), or with `-engine antigravity` and `-agy <path>`.
- Live functional telemetry in the Left Rail and transcript: an **AGENTS** monitor showing active subagents, their current tool step and token burn (with a `◇` header pill and `◇ Task` card), a **FILES** ledger listing edited/created files with `+add -del` line counts, a live session token & cache-hit % meter, and a quiet hairline per-turn receipt (`Worked for … · in/out tokens · % cached · cost · tools`) after every reply.
- `/saver` (and **Settings → Token saver preset**) lets you switch between `full`, `balanced` and `max` token-saving presets in one step.

### Changed

- Refreshed the interface with a new Atelier layout: a full-height Left Architectural Rail (keeping the vertical `│` divider immune to Thai/emoji width drift across terminals), an editorial monogram with a 2×2 Bento Quick Start grid and project stack chips, a floating composer aligned to the reading canvas, aligned `5h`/`7d`/`30d` quota bars, intra-line diff highlights, automatic folding of consecutive read-only tool calls (`Read ×N`, click or press `ctrl+o` to expand), a compact non-duplicated approval bar (press `d` to toggle full diff), a cleaner command palette search bar, and synced dark tokens with coloured diffs on the `/phone` page.

### Fixed

- Status bar shimmer animation now adapts its colours whenever you switch themes instead of staying on the initial theme's accent.
- Trailing background tint on inline-highlighted diff lines is preserved when stripping blank foreground padding codes.
- Multiple URLs on the same rendered line are all linked with OSC 8 hyperlinks instead of skipping the second link.


## [0.36.1] - 2026-11-20

### Fixed

- A free-tier quota no longer ends the turn. A per-minute limit (Google's "input tokens per minute exceeded") clears over a minute, but the retries waited 2 s, 5 s and 12 s and gave up at 19 s. The wait the server asks for is now read from the reply body when it isn't in a header (Google puts `retryDelay` there), the delays add up past a minute, and the error says what to do — wait, pick another model with `/model`, or enable billing — in one line instead of pasting the whole quota paragraph.
## [0.36.0] - 2026-11-20

### Added

- MCP servers can be switched on and off from `/mcp`: each one is a row with a switch, and turning it off stops its tools being offered without losing its settings or its token. With two servers adding 38 tools between them, that is 38 tools of context on every request you may not want. The choice is saved to the file the server came from, so it survives a restart. `teveus mcp enable NAME` and `teveus mcp disable NAME` do the same from the terminal, and `teveus mcp list` shows which are off.
## [0.35.0] - 2026-11-20

### Added

- MCP servers that sign you in with your browser work: when one answers 401 with an OAuth challenge (the `WWW-Authenticate: … resource_metadata="…"` most hosted servers use), `/mcp` offers **Sign in** instead of a token box. teveus registers itself as a public client with that server, opens your browser, and exchanges the code from a localhost callback for a token using PKCE, which it stores in your own `mcp.json` (0600) and sends only to that server.

### Fixed

- An MCP server behind a redirect connects. Go's HTTP client turns a redirected POST into a GET and drops the body, so one whose address was moved — a trailing slash added, http→https, a proxy canonicalising the path — received an empty GET and answered `-32601: This MCP endpoint only accepts POST`. The redirect is followed with the same method and body now, everywhere teveus makes a request (the 10-redirect limit still applies, and a caller that asked for a GET still gets one).

## [0.34.2] - 2026-11-20

### Fixed

- `/mcp` no longer stacks a copy of the server list into the transcript every time it runs: it is one panel, replaced in place.
- The "add a token" prompt names the code the server answered with (401, 403) instead of the call it failed on, which read as "the server answered initialize".
- A server's address and tools sit on their own lines under its name and state, so a long error no longer runs into the URL and the list is scannable. Output from a command keeps its `│` gutter when a path or URL is too long to wrap — it used to break without it and look like it had leaked out of the box.
- An MCP server that needs authorization says so in three words instead of a sentence that wrapped under every row; the menu offers the fix.
## [0.34.1] - 2026-11-20

### Added

- MCP servers from the terminal, in the same shape legacy CLI engine uses: `teveus mcp add --transport http --scope user pastel https://host/api/mcp`, `teveus mcp add --scope project notes npx -y some-server`, `teveus mcp list`, `teveus mcp remove --scope user pastel`. `--header "Authorization: Bearer …"`, `--env KEY=value` and `--approve` work too. `--scope user` writes your own `mcp.json` (no approval needed); `--scope project` writes `.mcp.json` here, which starts only once approved — pass `--approve` to trust it in the same call, and any later edit withdraws that.
## [0.34.0] - 2026-11-20

### Added

- `/mcp` is now a menu, one entry per server, and it offers what each server actually needs: **Approve** for a project's `.mcp.json`, **Add a token** when a server answered 401 (the prompt is masked and writes an Authorization header to your own `mcp.json`, never the project's), **Retry** for one that failed or whose config changed, and **Add a server** by hand — pick stdio or http, then type the command or URL. Failing servers show their error on one line instead of a header dump.

### Fixed

- Retrying an MCP server now reads its config from disk. It reused the copy the server started with, so a token added after a 401 never took effect.
## [0.33.13] - 2026-11-20

### Fixed

- A skill called as `/<skill>` now says where the skill lives. Its text links files beside it (`references/discovery.md`), and those are relative to the skill rather than to the project, so the model looked for them in the wrong directory and reported them missing — with the tech-me skill, every playbook. The Skill tool already did this; the slash command did not, and returned early whenever the skill filled in `$ARGUMENTS`.
## [0.33.12] - 2026-11-20

### Fixed

- The sidebar's border no longer jumps a cell to the right on some lines. Two things did it: the transcript added its one-cell gutter without decomposing Thai SARA AM first ("ทำ" is measured as one cell, drawn as two), and `fitWidth` then wrapped a row that had fitted into two, pushing everything below it down; on top of that, joining the two panes concatenated them, so a row a cell short pulled the border left. The gutter decomposes now, a fitted row is trimmed rather than wrapped, and `joinSides` pads to the column.
## [0.33.11] - 2026-11-20

### Changed

- Replies are easier to read. Heading levels now look different without reading the words: an h2 is set in capitals in the accent colour, h3 and below are dim, and the "## " marks glamour printed in front of every heading are gone. Nested list items are indented again (a sub-point used to sit flush with its parent). A bullet that wraps no longer runs straight into the next bullet — a gap marks where each wrapped item ends, while a list of one-line bullets stays dense.
## [0.33.10] - 2026-11-20

### Fixed

- Moving the cursor with the arrow keys redraws the message box. The box's drawing is cached, and the cache key covered the text, the mode and the cursor's line but not its column, so an arrow along a line left the old frame on screen until the next keystroke.
- The minimal-code prompt is a third of its size. Strict went from 659 tokens to 221, and every rule is still there; the text was restating itself three times. It is sent with every request, so it was costing more than the replies it was meant to shorten.

### Added

- Benchmarks for the things a person actually feels — a keystroke, an arrow, a wheel notch, a streamed chunk — in `internal/ui/render_bench_test.go`.
## [0.33.9] - 2026-11-20

### Fixed

- The arrow keys move the cursor in the message box again. With the kitty keyboard protocol on, the terminal sends them as "CSI 1;mods A", which the key decoder didn't know and dropped. Home, End and ctrl+arrow (a word at a time) decode now too.
- A reply's left edge is straight. Each block used to be indented by its own margin, so a heading started further left than a table and code sat further right still, while tool calls and rules added a gap of their own; now every block starts in the same column as the text around it.

## [0.33.8] - 2026-11-20

### Fixed

- The phone page no longer makes the app laggy. While it is on, every frame rebuilt the page's copy of the whole conversation and rescanned it for secrets: 52 ms a frame on a long session, which is more than a frame has. Each entry's line is now built once and kept until that entry changes, so a streamed reply costs 1.7 ms instead of 57 ms. /phone off still stops it, but it is no longer the workaround.

## [0.33.7] - 2026-11-19

### Added

- The redraw rate is a setting: `/fps 30`, `/fps 60` or `/fps 120`, also under Settings → Frame rate. 120 halves the delay between a keystroke and its echo, but while a reply streams every frame is a full repaint, and a terminal that can't keep up (over SSH, in tmux, a large window) shows that as lag. 60 is the Bubble Tea default and what every terminal keeps up with. It applies at startup, so the note tells you to restart.
## [0.33.6] - 2026-11-19

### Added

- teveus has its own layout for commands and skills: `.teveus/commands/<name>.md` and `.teveus/skills/<name>/SKILL.md`, in the project or in your home directory (the `.agent` spelling of both works too). A skill dropped there is `/<name>` in the `/` menu straight away, with no setup, on either engine — legacy CLI engine doesn't read those directories, so the app fills the command in before sending and the transcript still shows what you typed.

### Fixed

- Your skills and slash commands keep their own format and steps when the assistant-style savers are on. The concise answer style, minimal code levels and the private answer style now say they are only the default, so they no longer shorten a skill's checklist away.
- A skill the model loaded no longer disappears from the conversation when old tool output is dropped to save context, so a long task doesn't lose its steps half way.
- Subagents can load a skill and are told which ones exist, and they no longer run at a lower reasoning effort than you picked.
- Tool output wider than the window wraps instead of ending in `…`, so a long command result or URL is readable without expanding. Fence markers no longer flash as bare backticks while a reply streams in.
- Rendering no longer rewrites the transcript text, so copying a Thai reply (or saving the session) gives back the characters the model wrote.

## [0.33.5] - 2026-11-03

### Changed

- The window redraws about twenty times cheaper while a reply streams, so the spinner and the text no longer stutter. The sidebar, the frame padding and the sweep of light across the status bar were being rebuilt on every animation tick although none of them had changed. A frame is now 53 µs where it was 2.7 ms, and 2.3 ms in 0.29.

## [0.33.4] - 2026-11-03

### Changed

- A long reply no longer gets slower to draw as it grows. Every chunk used to re-wrap the whole answer so far, so the end of a long one re-laid-out thousands of words per chunk; it now wraps only the line still being written. A 4,000-word reply costs 60 µs per chunk where it cost 1.2 ms.

## [0.33.3] - 2026-11-03

### Changed

- Typing and scrolling show up about three times sooner. A key used to wait for the next 60 FPS tick of the renderer, and every frame rebuilt the input box from scratch; the renderer now runs at 120 FPS and the box is reused until something in it changes. Measured on a terminal: 13 ms per keystroke before, 4 ms now.

## [0.33.2] - 2026-11-03

### Changed

- Saving a conversation no longer rescans the whole transcript for secrets after every turn. Ordinary prose holds nothing a key pattern can match, so the scan stops at a cheap first check: a long session now saves in 2 ms instead of 160 ms, and a reply is no longer followed by a stall.
- A long saved conversation draws its blocks on every core at once instead of one after another.
- The usage bars in the sidebar keep their percentage on the same line as the bar. It was dropping onto a line of its own, one cell past the column.

### Fixed

- Start-up is as quick as it was before 0.32. A dependency update had made the width tables cost 23 ms at launch; the two libraries are pinned back.

## [0.33.1] - 2026-11-03

### Changed

- The window sends about a fifth of the bytes to the terminal it used to. Markdown replies were carrying a colour code around every blank that filled a line out to the width — a six-line answer came to 1,300 escape sequences, and a full screen was 53 KB on every redraw. Blanks no longer carry a colour, so a frame is 10 KB. Backgrounds and underlines are untouched.

## [0.33.0] - 2026-11-03

### Changed

- Drawing the window is roughly four times cheaper on a long conversation, so streaming a reply no longer makes the interface lag. The transcript is fitted to its column directly instead of through lipgloss, the sidebar is appended row by row, and a frame row is measured with a byte scan when it holds no colour or wide characters.

### Fixed

- The permission pill no longer says autopilot while the session is still asking. legacy CLI engine refuses `auto` on models that don't support it and keeps the old mode; teveus now puts that mode back on screen and shows the reason.

## [0.32.0] - 2026-11-01

### Added

- `/scrub` masks the secrets in conversations saved before this version. New conversations, prompt history and exports are masked as they are written, so an API key you pasted, or an `.env` a command printed, comes back as `[redacted:…abcd]`, with the last four characters left so you can tell which key it was.

### Changed

- The phone page listens on `127.0.0.1` unless you name another address, so reaching it from a phone goes through a tunnel you set up rather than your whole network. Binding wider still works (`-phone 0.0.0.0:8787`) and now says so, warning that the page is plain HTTP.
- Opening the phone link now trades its token for an `HttpOnly`, `SameSite=Strict` cookie and redirects to `/`. The token stops appearing in the address bar, the browser history and the requests the page makes, and other windows' pages no longer carry their links: tapping one asks this window's server to open it.

### Fixed

- Updating no longer leaves the app frozen on the installer's last line. teveus wraps the terminal's input so a mouse report that arrives in pieces isn't typed as text, and a program started with the terminal handed over — the updater, and legacy CLI engine's sign-in from `/login` — got that wrapper instead of the terminal itself. The command ran and finished, but the signal saying so never came back, so the window sat there until it was killed. Both now get the terminal directly, and a finished update still ends the app so the new version starts clean.

### Security

- The phone page can make permissions stricter but not looser. Switching to autopilot, and granting an "always allow" rule, now have to be done in the terminal, so a link that leaks can't hand the agent more than the window already had.
- Phone replies now carry `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY`, `nosniff`, a nonce-based Content-Security-Policy and no-store caching, and the server bounds header size and read, write and idle timeouts.
- Commands, background jobs, hooks and MCP servers no longer inherit your API keys and tokens: `*_API_KEY`, `*_TOKEN`, `*_SECRET`, `*_PASSWORD`, `AWS_*` and similar are dropped from their environment. An MCP server still gets the variables its own configuration lists.
- A shell command that names a credential store (`~/.ssh`, `~/.aws`, `~/.git-credentials`, teveus's own config directory, cloud metadata) now asks first even in autopilot, instead of running quietly.
- WebFetch no longer reaches this machine or its network. Loopback, private, link-local and CGNAT addresses and cloud metadata are refused on the first request and on every redirect, and the address actually connected to is checked, so a DNS answer can't change in between. A new `WebFetchLocal` setting turns this off for a local dev server.
- `/undo` and `/rewind` now give a file back its original permissions instead of a fixed `0644`, so a restored `0600` key file doesn't become world-readable.

## [0.31.0] - 2026-11-01

### Added

- Every response is now written to a usage ledger, `~/.config/teveus/usage.jsonl`: the model, the project, the four token counts, and the provider's own cost when it reports one. Cost and tokens used to live only in memory, so nothing outside a running teveus could report them; a menu bar monitor, a script or a spreadsheet can now read them. One JSON line per billed response, appended, so it can be followed while teveus runs. `TEVEUS_CONFIG` moves the ledger with the rest of the config directory.
- Skills and slash commands now live in teveus's own folders: `.teveus/skills` and `.teveus/commands` in the project, or `skills` and `commands` in the config directory to use them in every project. Skills follow the [Agent Skills](https://agentskills.io) format, so one written for another agent works unchanged, and `.agents` and `.teveus` are still read (teveus's own folders win when a name is defined twice).
- A skill's folder comes back with its instructions, so skills that bundle scripts or reference files next to `SKILL.md` work.
- Skills can say `disable-model-invocation: true` to stay out of the model's hands and only run when you type the command, and `user-invocable: false` to hide from the slash menu. Both are honoured wherever the skill sits.

### Fixed

- Reading your own skills no longer counts as reading the config directory. The config directory is off limits because it holds your API keys and rules, which also hid the skills in it; that exemption covers reading only, so a reply can't write a skill that you would later load.
- Models behind OpenCode and other gateways now report their real context window, so auto-compaction fires before a session outgrows it. Those gateways nest the limit as `limit.context` and the prices as `cost.text`, where OpenRouter uses a flat `context_length` and string prices; only the second shape was read, so the window came back as zero and compaction — which is skipped when the window is unknown — never ran. Prices were missing from the picker for the same reason.
- `max` reasoning effort now reaches models that take it. OpenAI-style APIs were capped at `high` three times over: in the protocol ceiling, in the request builder, and in the effect it had on the effort picker. A gateway that publishes each model's levels (`capabilities.reasoning.effort`, as OpenCode does) is now believed over that guess, so DeepSeek, which takes `low`/`high`/`max`, is no longer quietly held at `high`.

## [0.30.0] - 2026-11-01

### Fixed

- Long unbroken text no longer spills out of the chat column. Thai and Chinese are usually written without spaces, and a URL has none either, so a reply could draw straight over the sidebar. Such lines now wrap inside their own column, and the sidebar keeps its place on every row.
- A wrapped line no longer swallows the rest of its message. The wrapper reused the split slice's array for its output, and breaking one line appends more entries than it consumes, so the lines after it were overwritten and vanished — a long command in a `Bash` result could cut the reply short.
- Being stopped by the terminal no longer wrecks the screen. `ctrl+z` was handled, but the kernel can also stop the process on its own — `kill -TSTP`, a closing window, or a background process group reading the terminal (`SIGTTIN`, which the shell reports as `suspended (tty input)`). Those went unhandled, so the process stopped with the alternate screen, the key protocol and mouse capture still on, and the shell echoed every mouse report as text. They now restore the terminal before stopping and take it back on `fg`.
- The mouse keeps working after `fg`. Releasing the terminal turns mouse capture off, and restoring it doesn't turn it back on, so the wheel stopped scrolling after the first suspend until the app was restarted.
- Thai and Lao text no longer pushes the right-hand border inwards. The width libraries count SARA AM (`ำ`) as one cell while terminals draw two, so a line holding it measured a bit narrower than it drew, wrapped, and shifted everything below it — the sidebar edge wandered a row at a time. Tool output, the todo list, the sidebar's own sections, the status bar, the input box and the popups each build their text in a different place, and now each one measures it the way the terminal does.
- The frame is now forced to the window's size before it is drawn. A row that wraps, or a bottom area a line taller than measured, used to leave the previous frame showing through — a missing input border with the old status bar still on screen. Any such mistake is now clipped and padded instead of breaking the display.

### Changed

- Built with Go 1.27, whose runtime and standard library bring the fixes and speedups of that release. Releases are still built for the same platforms.
- Long sessions stay smooth. While a reply streams, teveus now redraws only the message that changed instead of rebuilding the whole transcript: a 6000-block session went from about 22 ms to 2.4 ms per chunk. The welcome text no longer lingers above the first message.

### Security

- Updated the libraries behind web fetching and images. A page that WebFetch downloads could previously make the HTML parser do quadratic work and stall the app; `govulncheck` now reports no vulnerabilities.

## [0.29.0] - 2026-10-26

### Changed

- The test suite covers much more of the app: the legacy CLI engine client is now exercised against a stand-in for the CLI, the store and search providers are verified, and every slash command, palette entry and event type is run at least once. Coverage went from 44% to 91% in the CLI package, 72% to 82% in the UI, and 77% to 78% in the engine.

## [0.28.0] - 2026-10-25

### Fixed

- `ctrl+z` suspends cleanly and `fg` brings teveus back. Before, the terminal stopped the process while the app was still in its alternate screen, so the shell came back printing into a screen that was never restored — stray `64;29;18M` text, and the window had to be closed. A signal that doesn't come from `ctrl+z` now restores the terminal before it stops the process.

## [0.27.0] - 2026-10-25

### Changed

- Replies on the phone page are formatted instead of shown as raw Markdown: headings, bold and italics, inline code, code blocks, lists, quotes and links, sized for a phone screen. The renderer builds the page's elements directly and only links to http(s), so a reply can't put its own HTML or a script link on the page.

## [0.26.0] - 2026-10-25

### Fixed

- Effort now means the same thing everywhere. The level you pick is lowered to what the model actually takes — `max` on an OpenAI-style API sends `high` instead of a word it rejects — and the sidebar shows the level in use, with `(max capped)` when your pick had to come down.
- A model that refuses the effort setting is remembered, so the next request doesn't spend a retry on the same refusal. The refusal is paid once ever, and announced once in the conversation instead of failing silently.

## [0.25.0] - 2026-10-25

### Changed

- Minimal code now states four rules instead of examples: take the answer's shape from the request, add what was asked for and nothing else; when a request reads two ways, the simpler value wins; a public name is a promise; a standard-library call is the implementation. Strict ends with a line-by-line pass over the diff and a check that the leaner result still does the whole job.
- A reply with neither words nor a tool call is asked again instead of ending the turn silently, which looked like the agent had given up.
- On an OpenCode Go plan, the cost you see is the list price of the tokens instead of $0, so the sidebar and the turn footer show what the work would have cost.

## [0.23.0] - 2026-10-25

### Added

- `/commit` finishes the job: it checks there is something to commit, then the AI stages what this work touched, writes the message in your project's style and makes the commit — no trip to another terminal. Add words (`/commit only the parser`) to steer what goes in. It never commits secrets, never uses `--no-verify`, and never pushes.

## [0.22.0] - 2026-10-25

### Added

- Type while the agent is working and it now reads you at its next step instead of waiting for the whole turn to finish: the message joins the running conversation between tool calls, and appears in the transcript where it landed. On the API engine the box says "Say it now"; legacy CLI engine has no way to take a message mid-turn, so there it still queues for the end of the turn.

## [0.21.0] - 2026-10-25

### Added

- Messages sent from the phone while a turn is still running now wait their turn in view: the page lists them under the composer ("next: …", "then: …") and sends them in order as soon as the current work finishes, instead of appearing to vanish.

## [0.20.0] - 2026-10-25

### Added

- The phone page shows the sub-windows the terminal opens — `/model`'s list, `/effort`'s slider, an API-key field, the "do you trust this folder?" question — and you can answer them from the phone. Before, those commands ran but their window only appeared in the terminal.

## [0.19.1] - 2026-10-25

### Changed

- The README now covers the phone page: what it does, how to keep it off a network you don't trust, and how to revoke its link.

## [0.19.0] - 2026-10-25

### Fixed

- After an update, teveus now quits to a clean shell and tells you to start it again, instead of sitting in a terminal that ignored ctrl+c and had to be closed with the window's button. The phone page shuts down too, so its port is released.

## [0.18.0] - 2026-10-25

### Fixed

- The phone page no longer zooms: pinch, double-tap and iOS's zoom-on-focus are all held off, so the layout stays put while you type.

## [0.17.0] - 2026-10-25

### Added

- The phone page runs your slash commands: type `/` or tap the `/` key to get a searchable list of everything the app takes, and picking one runs it as if you had typed it.

### Changed

- The phone page is quieter and denser: one status line, replies as plain text rather than cards, and tool calls as slim indented lines, so more of the conversation fits on a phone screen.

## [0.16.0] - 2026-10-25

### Added

- The phone page lists your other teveus windows too, not just the sessions in one: run teveus in several terminal tabs and all of them show up with what each is doing. Tapping one opens that window's page.
- Every window shares one link, so saving it once on your phone reaches all of them.

### Fixed

- A window that was idle served nothing to the phone page; it now keeps its state current.

## [0.15.0] - 2026-10-25

### Added

- The phone page can switch between your open sessions, showing which are idle, working or waiting for approval.
- The phone link no longer changes between runs, so you can save it on your phone's home screen once. Delete `~/.config/teveus/phone-token` to give out a new one.

## [0.14.0] - 2026-10-25

### Added

- `/phone` turns the phone page on or off and prints its link again.
- Switch permission mode from the phone page's header, and see why a tool asked, the command or file it would touch, and what denying does.

### Fixed

- The phone page's link now opens: it names an address the page really listens on, and the page moves to the next free port when 8787 is taken instead of failing quietly.
- The phone page reads like a chat, with your messages on the right, replies as cards and tools as quiet lines, and it opens on the newest message.

## [0.13.0] - 2026-10-25

### Added

- Prompt and approve from a phone. `/settings` → Phone page turns on a small local web page whose link you open on your phone: you can type a message, watch the replies, and allow or deny tools. It's off by default; anyone with the link can prompt and approve while it's on.

## [0.12.0] - 2026-10-25

### Added

- With OpenCode Go, the sidebar shows how much of your rolling, weekly and monthly allowances you've used, with reset times.

## [0.11.0] - 2026-10-25

### Added

- Connect OpenCode Go or OpenCode Console with `/login`. Go requests carry the session ID OpenCode asks for, so long conversations keep their routing and prompt cache.

## [0.10.0] - 2026-10-25

### Added

- Windows: install with PowerShell, and let teveus update itself with the same verified installer.
- The welcome screen suggests actions that fit the project it finds, such as running its tests or explaining its code.

### Changed

- The welcome screen uses the teveus block wordmark again instead of spaced-out letters.

## [0.9.0] - 2026-10-25

### Changed

- A cleaner, easier-to-read look: a teal-and-violet dark theme, brighter text, calmer section labels, card-style messages, simpler tool output, and a redesigned welcome screen, input box and approval prompt.

### Fixed

- On Windows, interrupting a shell command (or letting it time out) now stops the programs it started, instead of leaving them running.

## [0.8.0] - 2026-10-25

### Added

- `/rewind` shows the files and a diff of what it will change before anything is touched: press enter to restore, or esc to go back.

## [0.7.0] - 2026-10-25

### Added

- `/rewind` restores the conversation and the files it changed to before any earlier turn, not just the last one (Direct API engine).

### Security

- Updated the Go build to 1.26.10, fixing a standard-library certificate-check vulnerability.

## [0.6.7] - 2026-10-13

### Changed

- Uses less CPU while idle: the screen refresh slows down when nothing is running.

## [0.6.6] - 2026-10-09

### Fixed

- The waiting-message queue uses a plain marker instead of emoji.

## [0.6.5] - 2026-10-09

### Added

- Messages you type while a reply is still running now wait in a faint queue above the input and send one after another, instead of interrupting the turn.
- Click a waiting message (or press ctrl+e) to pull it back into the input and edit it.

### Fixed

- The side panel no longer breaks the saver list mid-line, and shows the current model.

## [0.6.4] - 2026-10-09

### Fixed
- Copying code or text that wrapped across several lines on screen now pastes it as one line, the way it was written, and code indented with tabs keeps its tabs.

## [0.6.3] - 2026-10-04

### Fixed
- Scrolling fast with the mouse or trackpad could still type text like `[<65;28;24M` into the message box while the screen was busy redrawing.

## [0.6.2] - 2026-10-04

### Fixed
- Scrolling with the mouse or trackpad could type text like `[<65;28;24M` into the message box, in terminals that send mouse events in pieces.
- `cmd+v` with only an image on the clipboard now attaches the image instead of doing nothing.

## [0.6.1] - 2026-09-24

### Fixed
- Scrolling with the mouse wheel could fill the message box with your earlier prompts instead of scrolling the conversation, in terminals that turn the wheel into arrow keys. The wheel no longer sends arrow keys while teveus is open, so ↑ and ↓ only browse your earlier prompts.

### Added
- `shift+↑` and `shift+↓` scroll the conversation, next to the mouse wheel and `pgup`/`pgdn`.

## [0.6.0] - 2026-09-24

### Added
- teveus asks "Do you trust this folder?" the first time you open it in a folder, before anything is read or started. Answer yes once and it doesn't ask again there or in the folders inside it; answer no and it exits.
- Links in the conversation are clickable: cmd+click (ctrl+click on Windows and Linux) opens them in terminals that support links, including ones too long to fit on one line.

### Fixed
- Scrolling down could suddenly scroll the conversation up instead, after a mouse release the terminal never reported (for example when you cmd+clicked a link). A drag that lost its release now ends.

## [0.5.0] - 2026-09-24

### Added
- Your own slash commands and skills on the Direct API engine. Markdown files in `.teveus/commands/` (for example `review.md` becomes `/review`, with `$ARGUMENTS` and `$1` filling in what you type after it) and in `.teveus/skills/`, in the project or in `~/.config/teveus`, show up in the `/` menu. The model can also load a skill on its own when a task matches it.
- `/hooks`: run your own commands before or after the model's tool calls, such as a formatter after each edit or a check that blocks a command. They are kept in teveus's settings folder, never in the project, so a repository can't run commands by itself.
- Long-running commands in the background on the Direct API engine: the model can start a dev server or a watcher, read its output later and stop it. They all stop when you close the session.
- Notebooks (`.ipynb`) on the Direct API engine: the model reads them cell by cell, without the bulky outputs, and can replace, insert or delete a cell.
- `/search text` finds words in the open conversation (pick a match to jump to it) and in your earlier conversations in this folder (pick one to resume it).
- `/worktree`, or "New session in a git worktree" in `/sessions`: a session gets its own copy of the repository on its own branch, so several sessions can edit at once without overwriting each other. Closing it removes the copy unless it holds uncommitted work.
- `/subagent` (or `/settings` → Research subagent model): run the research subagents on a cheaper model. Off until you choose one; they use the conversation's model by default, and fall back to it if the chosen one can't be reached.
- What each session has used shows in `/sessions`, with the total, and in the status bar when the sidebar is hidden.

### Changed
- Long sessions on the Direct API engine use fewer tokens without losing anything: big tool output that is many steps old (a file read, a test log) is replaced in what the model is sent by a one-line note, and the model runs the tool again if it needs it. It happens in batches so the provider's prompt cache keeps working, and your transcript and `/resume` still show the full output.
- Reading a file that hasn't changed since the model last read it now answers "unchanged, it's above" instead of sending the file again.
- When a conversation nears the model's context limit, old tool output is dropped first, and the conversation is only summarised if that isn't enough. That saves the cost of the summary.
- A session you aren't looking at now sends a desktop notification whenever it finishes or needs approval, naming the session, however short its turn was.

## [0.4.0] - 2026-09-24

### Added
- Several conversations at once in one window. `/sessions` lists them and lets you start, switch to or close one; `alt+1` to `alt+9` jump straight to a session. Sessions keep working while you look at another, and a line of tabs under the header names each one, with `●` for one that is working and `!` for one waiting for your approval. On macOS Terminal, turn on "Use Option as Meta Key" for the `alt` keys.

### Security
- Built with Go 1.26.8, which fixes six vulnerabilities in Go's standard library (net/http, crypto/tls, net/url, encoding/xml and encoding/asn1). CI now checks for known vulnerabilities on every push.

### Changed
- Typing `/` now lists only the eleven commands most people need (`/model`, `/login`, `/sessions`, `/mode`, `/resume`, `/undo`, `/diff`, `/clear`, `/settings`, `/help`, `/exit`). Every other command, including legacy CLI engine's own, still works and appears as soon as you type part of its name.
- Commits and pull requests made through teveus no longer carry a "Co-Authored-By" or "Generated with" line: not from legacy CLI engine, and not from the Direct API engine. To bring them back, turn on "Credit AI in commits" in `/settings`.

## [0.3.2] - 2026-09-23

### Added
- teveus tells you when a new version is out and asks before updating, showing what's new. It checks GitHub at most once a day; choose "Later", skip that version, or turn checks off in `/settings`. `/update` checks right away.
- Updating from inside teveus uses the way you installed it (the installer, with its checksum check, or `go install`).

### Changed
- The legacy CLI engine notice and the update prompt are easier to scan, with a colour for each point and each choice.
- The installer's closing message now says to connect legacy CLI engine with `/login`.

## [0.3.1] - 2026-09-23

### Changed
- teveus now starts with nothing connected. Choose where the AI comes from with `/login`: your installed legacy CLI engine, or any provider with your own key.
- Before legacy CLI engine is connected for the first time, teveus explains that it runs your own legacy CLI engine under Anthropic's terms and asks you to confirm. The notice appears only when you choose legacy CLI engine, and only once.

### Fixed
- Popups opened in the background (like the legacy CLI engine notice) no longer push the bottom of the screen out of view.

## [0.3.0] - 2026-09-23

### Added
- `/effort` sets how hard the model thinks, from `low` to `max`, on both engines. Models that don't support it simply run at their default.
- Settings with levels (effort, minimal code, guidance) use a coloured slider: move with ← →, and the whole box takes the colour of the level you pick.
- `/minimal` asks the model to write only the code the task needs (off, lite, full or strict), and `/trim` reviews your changes for code you don't need.
- `/purge` deletes saved conversations and prompt history in one step.
- A privacy page ([PRIVACY.md](https://github.com/stawan15/teveus/blob/main/PRIVACY.md)) listing exactly what is sent where and what is stored, and a security page ([SECURITY.md](https://github.com/stawan15/teveus/blob/main/SECURITY.md)) with a private way to report problems.

### Changed
- The usage savers (short answers, lean tools, minimal code) are now off until you turn them on.
- Saved conversations are deleted after 30 days. Change this with `keepSessionsDays` in settings, or set it to `-1` to keep them.

### Fixed
- When a provider is busy or rate-limited, teveus waits and tries again (up to three times) instead of stopping.
- A reply cut off by the model's output limit no longer runs a half-written tool call.
- Anthropic models used through the Direct API now keep their reasoning between tool calls, as the API requires.

### Security
- teveus's file tools can no longer read or change credential files (API keys, SSH keys, cloud logins, legacy CLI engine's login) in any mode.
- Reading or searching outside your project asks first, and auto-edit mode only edits files inside the project.
- Plan mode asks before using the web.
- Prompt history and settings are saved readable only by you.

## [0.2.0] - 2026-09-23

### Added
- Paste or drop images: drop a screenshot on the terminal or press `ctrl+v`, and it's attached as `[Image #1]`. Large images are scaled down automatically.
- `shift+enter` starts a new line (or `\` then `enter` in terminals that can't tell the keys apart).
- Long pastes fold into `[Pasted text #1 +40 lines]` so the input stays tidy.
- For the Direct API engine:
  - reading web pages, and web search with a Brave or Tavily key
  - sub-agents that research in parallel
  - MCP servers from `.mcp.json`, started only after you approve them with `/mcp`
  - "always allow" rules saved per project, managed with `/permissions`
  - long conversations compacted automatically before they outgrow the model
- `teveus -p "…"` runs one prompt without the interface, for scripts (`-json` adds cost and token counts).
- Faint lines between turns make long conversations easier to follow.

### Changed
- The README explains that teveus is independent of Anthropic and runs your own legacy CLI engine.

### Fixed
- Long conversations scroll and stream much faster.
- Wide approval prompts no longer overflow small windows.

## [0.1.2] - 2026-09-23

### Fixed
- Thai text containing "ำ" no longer breaks the layout (lines shifted, the header disappeared, parts of the screen were drawn twice).

## [0.1.1] - 2026-09-23

### Fixed
- `teveus -version` shows the right version when installed with `go install`.

## [0.1.0] - 2026-09-23

### Added
- First release: a friendly terminal for AI coding with two engines behind one interface.
  - legacy CLI engine: runs your installed legacy CLI engine.
  - Direct API: your own keys for OpenAI, Anthropic, Google Gemini, OpenRouter (with browser login), Groq, DeepSeek, xAI, Mistral, any OpenAI-compatible service, or local models with Ollama and LM Studio.
- Every change is shown as a coloured diff and waits for your approval. Four plain-language modes: ask first, auto-edit, plan only, autopilot.
- Command palette (`ctrl+k`), `@` to mention files, prompt history, `/undo`, `/resume`, `/diff` and `/export`.
- Sidebar with cost, context size, plan progress and usage limits.
- Six themes including high contrast, three guidance levels, reduce motion, and full keyboard use.
- A three-step first-run setup.

[Unreleased]: https://github.com/stawan15/teveus/compare/v0.42.1...HEAD
[0.42.2]: https://github.com/stawan15/teveus/compare/v0.42.1...v0.42.2
[0.42.1]: https://github.com/stawan15/teveus/compare/v0.42.0...v0.42.1
[0.42.0]: https://github.com/stawan15/teveus/compare/v0.41.0...v0.42.0
[0.41.0]: https://github.com/stawan15/teveus/compare/v0.40.0...v0.41.0
[0.40.0]: https://github.com/stawan15/teveus/compare/v0.39.6...v0.40.0
[0.39.6]: https://github.com/stawan15/teveus/compare/v0.39.5...v0.39.6
[0.39.5]: https://github.com/stawan15/teveus/compare/v0.39.4...v0.39.5
[0.39.4]: https://github.com/stawan15/teveus/compare/v0.39.3...v0.39.4
[0.39.3]: https://github.com/stawan15/teveus/compare/v0.39.2...v0.39.3
[0.39.2]: https://github.com/stawan15/teveus/compare/v0.39.1...v0.39.2
[0.39.1]: https://github.com/stawan15/teveus/compare/v0.39.0...v0.39.1
[0.39.0]: https://github.com/stawan15/teveus/compare/v0.38.3...v0.39.0
[0.38.3]: https://github.com/stawan15/teveus/compare/v0.38.2...v0.38.3
[0.38.2]: https://github.com/stawan15/teveus/compare/v0.38.1...v0.38.2
[0.38.1]: https://github.com/stawan15/teveus/compare/v0.38.0...v0.38.1
[0.38.0]: https://github.com/stawan15/teveus/compare/v0.37.3...v0.38.0
[0.37.3]: https://github.com/stawan15/teveus/compare/v0.37.2...v0.37.3
[0.37.2]: https://github.com/stawan15/teveus/compare/v0.37.1...v0.37.2
[0.37.1]: https://github.com/stawan15/teveus/compare/v0.37.0...v0.37.1
[0.37.0]: https://github.com/stawan15/teveus/compare/v0.36.1...v0.37.0
[0.36.1]: https://github.com/stawan15/teveus/compare/v0.36.0...v0.36.1
[0.36.0]: https://github.com/stawan15/teveus/compare/v0.35.0...v0.36.0
[0.35.0]: https://github.com/stawan15/teveus/compare/v0.34.2...v0.35.0
[0.34.2]: https://github.com/stawan15/teveus/compare/v0.34.1...v0.34.2
[0.34.1]: https://github.com/stawan15/teveus/compare/v0.34.0...v0.34.1
[0.34.0]: https://github.com/stawan15/teveus/compare/v0.33.13...v0.34.0
[0.33.13]: https://github.com/stawan15/teveus/compare/v0.33.12...v0.33.13
[0.33.12]: https://github.com/stawan15/teveus/compare/v0.33.11...v0.33.12
[0.33.11]: https://github.com/stawan15/teveus/compare/v0.33.10...v0.33.11
[0.33.10]: https://github.com/stawan15/teveus/compare/v0.33.9...v0.33.10
[0.33.9]: https://github.com/stawan15/teveus/compare/v0.33.8...v0.33.9
[0.33.8]: https://github.com/stawan15/teveus/compare/v0.33.7...v0.33.8
[0.33.7]: https://github.com/stawan15/teveus/compare/v0.33.6...v0.33.7
[0.33.6]: https://github.com/stawan15/teveus/compare/v0.33.5...v0.33.6
[0.33.5]: https://github.com/stawan15/teveus/compare/v0.33.4...v0.33.5
[0.33.4]: https://github.com/stawan15/teveus/compare/v0.33.3...v0.33.4
[0.33.3]: https://github.com/stawan15/teveus/compare/v0.33.2...v0.33.3
[0.33.2]: https://github.com/stawan15/teveus/compare/v0.33.1...v0.33.2
[0.33.1]: https://github.com/stawan15/teveus/compare/v0.33.0...v0.33.1
[0.33.0]: https://github.com/stawan15/teveus/compare/v0.32.0...v0.33.0
[0.32.0]: https://github.com/stawan15/teveus/compare/v0.31.0...v0.32.0
[0.31.0]: https://github.com/stawan15/teveus/compare/v0.30.0...v0.31.0
[0.30.0]: https://github.com/stawan15/teveus/compare/v0.29.0...v0.30.0
[0.29.0]: https://github.com/stawan15/teveus/compare/v0.28.0...v0.29.0
[0.28.0]: https://github.com/stawan15/teveus/compare/v0.27.0...v0.28.0
[0.27.0]: https://github.com/stawan15/teveus/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/stawan15/teveus/compare/v0.25.0...v0.26.0
[0.25.0]: https://github.com/stawan15/teveus/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/stawan15/teveus/compare/v0.23.0...v0.24.0
[0.23.0]: https://github.com/stawan15/teveus/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/stawan15/teveus/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/stawan15/teveus/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/stawan15/teveus/compare/v0.19.1...v0.20.0
[0.19.1]: https://github.com/stawan15/teveus/compare/v0.19.0...v0.19.1
[0.19.0]: https://github.com/stawan15/teveus/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/stawan15/teveus/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/stawan15/teveus/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/stawan15/teveus/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/stawan15/teveus/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/stawan15/teveus/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/stawan15/teveus/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/stawan15/teveus/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/stawan15/teveus/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/stawan15/teveus/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/stawan15/teveus/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/stawan15/teveus/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/stawan15/teveus/compare/v0.6.7...v0.7.0
[0.6.7]: https://github.com/stawan15/teveus/compare/v0.6.6...v0.6.7
[0.6.6]: https://github.com/stawan15/teveus/compare/v0.6.5...v0.6.6
[0.6.5]: https://github.com/stawan15/teveus/compare/v0.6.4...v0.6.5
[0.6.4]: https://github.com/stawan15/teveus/compare/v0.6.3...v0.6.4
[0.6.3]: https://github.com/stawan15/teveus/compare/v0.6.2...v0.6.3
[0.6.2]: https://github.com/stawan15/teveus/compare/v0.6.1...v0.6.2
[0.6.1]: https://github.com/stawan15/teveus/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/stawan15/teveus/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/stawan15/teveus/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/stawan15/teveus/compare/v0.3.2...v0.4.0
[0.3.2]: https://github.com/stawan15/teveus/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/stawan15/teveus/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/stawan15/teveus/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/stawan15/teveus/compare/v0.1.2...v0.2.0
[0.1.2]: https://github.com/stawan15/teveus/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/stawan15/teveus/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/stawan15/teveus/releases/tag/v0.1.0
