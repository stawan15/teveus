# AGENTS.md

This file provides guidance to AI coding agents when working with code in this repository.

teveus is a Go terminal UI (Bubble Tea, Lip Gloss, Glamour) for an AI coding assistant. It runs its own agent loop against provider APIs using the user's own API keys (OpenAI, Anthropic, Gemini, OpenRouter, Groq, DeepSeek, xAI, Mistral, OpenCode, Ollama, LM Studio, or a custom OpenAI-compatible endpoint). There is one engine: `internal/agent`.

## Commands

```sh
go build -o teveus . && ./teveus        # run in any project dir; flags: -model -mode -resume -theme
go vet ./... && go test ./...           # what CI runs (ubuntu + macos/windows, plus staticcheck and govulncheck on ubuntu); live/smoke tests skip unless env vars are set
go test ./internal/agent -run TestPlanModeRefusesEdits -v   # single test
LIVE_MODEL=google/gemini-3.5-flash go test ./internal/agent -run Live -v   # real provider, uses keys saved by /login
SNAP=1 go test ./internal/ui -run TestHelpAndSettings -v   # log rendered screens from UI tests
docs/record.sh                          # re-record docs/demo.gif from a scripted session
python3 docs/bench/bench.py             # benchmark against OpenCode (costs real tokens)
```

**Changelog.** Every user-visible change adds a line under `## [Unreleased]` in CHANGELOG.md, written for users (what they can now do, not how). To release: rename that heading to `## [x.y.z] - date`, add an empty `## [Unreleased]` and the compare links at the bottom, run `python3 docs/changelog.py` (the website reads `docs/changelog.json`; a test fails if they drift), then tag `vx.y.z`. The release workflow publishes that section as the GitHub release notes and fails if it's missing. Use absolute URLs in the changelog: it is shown on other sites.

Releases are built by GoReleaser (`.goreleaser.yaml`, `release.yml`), which injects `main.version` via ldflags; `go install` builds fall back to the module version from build info.

## Architecture

**One engine behind the backend interface.** `backend.Backend` (`internal/backend/backend.go`) is what the UI drives: `Events()`, `Send`, `SendImages`, `Interrupt`, `SetPermissionMode`, `SetModel`, `Allow`/`Deny`, `Close`. `internal/agent.Engine` implements it. Events are the typed interfaces in `internal/backend/events.go`.

`internal/agent` is teveus's agent. `provider.go` defines providers and a `Client` interface with two wire protocols (`openai.go` for all OpenAI-compatible providers, `anthropic.go`). `tools.go` implements Read/Write/Edit/Bash/Grep/Glob/TodoWrite; `web.go` WebFetch and WebSearch (Brave/Tavily keys, listed in `SearchProviders`); `subagent.go` the Task tool (a read-only subagent whose events carry the Task call as `Parent`) and `Engine.tools()`, the per-request tool list; `mcp.go` MCP servers over stdio and Streamable HTTP (`.mcp.json` needs approval, recorded by file hash); `permissions.go` saved allow/deny rules. `engine.go` runs the turn loop (`loop`, shared by the main conversation and subagents), permission asks, plan mode, `/compact` and auto-compaction, and undo. Credentials live in `auth.go` (`~/.config/teveus/auth.json`), sessions in `session.go`.

Engine-only features (e.g. `Undo`, `AddContext`, `Reload`) are reached by type-asserting the backend to `*agent.Engine`.

**UI (`internal/ui`).** A single Bubble Tea `Model` (`model.go`). `m.engine` is `"api"` when connected and `""` when no provider is configured yet. `start()` launches `agent.Start` with the model, mode, and resume ID. `listen()` reads one event per `tea.Cmd` and tags it with a generation counter `m.gen`, so events from a replaced backend (`/clear`, resume) are dropped. `handleEvent` turns events into transcript `block`s, and `render.go` renders them with per-block caching (`invalidate()`).
- `commands.go`: `localCmds` are slash commands handled by the app. Pickers, the palette, and the `@` file popup share `popup.go`.
- `keys.go`: kitty keyboard protocol (shift+enter) decoding and long-paste folding. `images.go`: dropped/pasted image paths and ctrl+v clipboard images, scaled down before sending. `headless.go`: `teveus -p`. `scroller.go`: the transcript viewport. `screen_test.go` checks no frame is taller or wider than the window.
- `slider.go` is the ← → level picker used for `/effort` (`effort.go`: `output_config.effort` on Anthropic and `reasoning_effort` on OpenAI-style APIs, dropped and retried when a model rejects it) and CLI commands whose options form a scale. Anthropic thinking blocks are kept in `Message.Reasoning` and sent back unchanged. Old tool results are kept in context and Read results are sent in full; `/compact` and overflow auto-compaction remain as context-limit safety.
- `styles.go`: themes. `view.go`: layout, sidebar, status bar. `selection.go`: mouse drag-select/copy. `login.go`: `/login` flows including OpenRouter OAuth.
- Settings persist in `~/.config/teveus/` (`configDir()` in `extras.go`); `TEVEUS_CONFIG` overrides it, and UI tests set it to `t.TempDir()` so they don't touch real settings.

**Provider API terms.** teveus is not affiliated with Anthropic or any other provider. The Anthropic provider uses API keys only (`x-api-key`): never add an OAuth/credential login flow that reads another app's login files, and do not send client identity headers. All providers are accessible only through the user's own API keys or local servers.

**Privacy and safety (keep PRIVACY.md and SECURITY.md true).** teveus sends nothing on its own except the daily update check (`update.go`: one GET to api.github.com, off with `noUpdateCheck`, never for source builds, and it asks before installing): no telemetry or analytics. Any change that makes a new network request, stores new data, or changes a safeguard must update PRIVACY.md / SECURITY.md in the same change. File tools go through `Engine.sensitive` (credential stores, blocked in every mode) and `Engine.inProject` (outside the project always asks, except autopilot); new file tools must be added to `toolPaths`. Files in the config dir are written with `writePrivate` (0600).

**Testing patterns.** Agent tests use an `httptest` server that returns scripted SSE replies (`script` in `internal/agent/engine_test.go`). UI tests build a `Model` directly and feed it `tea.Msg`s (see `api_test.go`, `selection_test.go`).
