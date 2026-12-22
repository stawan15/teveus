> **Read-only mirror:** Development happens on [GitLab](https://gitlab.com/sutipojr/teveus). This GitHub repository is mirrored automatically; please open issues and merge requests on GitLab.

<div align="center">

# teveus

**A free, open-source AI coding assistant for your terminal.**
Bring your own API key for OpenAI, Anthropic, Gemini, OpenRouter, or a local model and work in one fast, clean terminal UI.

[Website](https://www.teveus.xyz) · [Docs](https://www.teveus.xyz/docs) · [Releases](https://www.teveus.xyz/releases)

![teveus fixing a bug: the AI reads the code, proposes a change, you approve it](docs/demo.gif)

</div>

## Install

**macOS and Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/stawan15/teveus/main/install.sh | sh
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/stawan15/teveus/main/install.ps1 | iex
```

Works on macOS, Linux, and 64-bit Windows. Run the same installer again to update.

## Get started

1. Open a terminal in your project folder.
2. Run `teveus`, then connect an AI with `/login` (OpenRouter browser login, or an API key for OpenAI, Anthropic, Gemini, or another provider). Nothing is connected until you choose.
3. Type what you want in plain language (for example, *"find the bug in the login page and fix it"*) and press **enter**.

teveus shows every file edit and command **before** it runs. Press **y** to allow or **n** to deny.


## Screenshots

| Approve changes before they happen | Every action one search away |
|:---:|:---:|
| ![Approval prompt showing the exact diff](docs/approval.png) | ![Command palette](docs/palette.png) |
| **Welcome screen** | **Live theme preview** |
| ![Welcome screen](docs/welcome.png) | ![Theme picker](docs/theme.png) |

## Features

### AI
- **Use any provider:** OpenAI, Anthropic API, Gemini, OpenRouter (including free models), Groq, DeepSeek, xAI, Mistral, OpenCode (Go or Console), or local models (Ollama, LM Studio).
- **Images and long pastes:** Drop a screenshot into the terminal or press `ctrl+v` to paste an image. Long pastes fold cleanly into `[Pasted text #1 +40 lines]`.

### Safety and control
- **Diffs before edits:** Review every change as a coloured diff and approve or deny it first.
- **Permission rules:** Save per-project rules like "always allow `go test`" and manage them with `/permissions`.
- **Undo and rewind:** `/undo` reverts the last file change; `/rewind` previews diffs and restores any earlier turn.
- **Sessions:** Run parallel conversations with `/sessions` (`alt+1` to `alt+9`).

### Tools and customization
- **Web, MCP, and sub-agents:** Fetch web pages, search the web (Brave or Tavily key), connect `.mcp.json` servers, and run parallel research sub-agents.
- **Commands, skills, and hooks:** Load custom slash commands and [Agent Skills](https://agentskills.io) from `.teveus/commands` and `.teveus/skills` (`.agent` and `.agents` directories are also supported). Use `/hooks` to run shell commands before or after tool calls.
- **Search and resume:** `/resume` reopens past sessions; `/search text` searches across your current and previous conversations.
- **Themes and layout:** 8 themes (`signal` default, `minimal`, `teal`, `tokyo-night`, `catppuccin`, `gruvbox`, `high-contrast`, `light`).

## Keys to know

You only need the first three. Press **`?`** inside teveus to see all shortcuts.

| Key | Action |
|---|---|
| `enter` | Send message |
| `shift+enter` | New line (or `ctrl+j`, or `\` then `enter`) |
| `ctrl+k` | Open command palette |
| `?` | Show all shortcuts |
| `shift+tab` | Cycle mode: **ask first** -> **auto-edit** -> **plan only** -> **autopilot** |
| `@` | Attach a file by name |
| `ctrl+v` | Paste an image from clipboard |
| `esc` `esc` | Stop the current task |
| Mouse drag | Select and copy text |
| `ctrl+c` `ctrl+c` | Quit |

## Commands

Type `/` to browse commands, or keep typing to filter.

| Command | Action |
|---|---|
| `/login` | Connect an AI provider |
| `/model` | Switch model (search by name or type `free`) |
| `/effort` | Adjust reasoning effort (auto, low, up to max) |
| `/undo` | Undo the last file change |
| `/rewind` | Preview and restore an earlier turn |
| `/sessions` | Manage multiple conversations (`alt+1` to `alt+9` to switch) |
| `/resume` | Reopen an earlier conversation |
| `/search` | Search text across current and past conversations |
| `/hooks` | Configure commands that run around tool calls |
| `/diff` | View current changes |
| `/settings` | Open preferences |
| `/mcp` | Manage MCP servers (toggle on/off, OAuth sign-in, approve `.mcp.json`, add/retry) |
| `/permissions` | Manage saved tool allow/deny rules |
| `/update` | Check for and install updates |
| `!command` | Run a shell command directly (e.g. `!npm test`) |

## Connect other AI providers

Run `/login` inside teveus and choose:

- **OpenRouter:** Browser OAuth login with no key to copy. Hundreds of models; type `free` in `/model` to filter free ones.
- **OpenAI, Anthropic, Gemini, Groq, DeepSeek, xAI, Mistral, OpenCode:** Paste an API key (verified before saving and stored locally). For OpenCode, choose Go (subscription) or Console (pay-as-you-go).
- **Ollama or LM Studio:** Works automatically when running locally.

## Scripting and CLI

Run a single prompt without the interactive UI:

```sh
teveus -p "your prompt"
teveus -p "your prompt" -json   # include cost and token counts
```

Tools requiring approval are denied in headless mode unless you pass `-mode acceptEdits` or `-mode auto`.

Manage MCP servers from the command line:

```sh
teveus mcp add --transport http --scope user pastel https://host/api/mcp
teveus mcp add --scope project notes npx -y @modelcontextprotocol/server-filesystem ~/notes
teveus mcp list
teveus mcp enable pastel
teveus mcp disable pastel
teveus mcp remove --scope user pastel
```

## FAQ

<details>
<summary><b>How do I pay for AI usage?</b></summary>

teveus only uses the API providers you connect with your own keys. You pay your chosen provider per token; teveus is free and collects no payment.
</details>

<details>
<summary><b>Is teveus affiliated with Anthropic or other providers?</b></summary>

No. teveus is an independent open-source project and is not affiliated with, endorsed by, or supported by Anthropic, Google, or any other AI provider.
</details>

<details>
<summary><b>How do I select and copy text?</b></summary>

Drag with the mouse to select text; it copies automatically on release. Double-click selects a word and triple-click selects a line.
Press `ctrl+y` to copy the entire last reply, or run `/mouse` to use your terminal's native selection.
</details>

<details>
<summary><b>Where are my settings and keys stored?</b></summary>

In `~/.config/teveus/`. API keys are stored in `auth.json` with `0600` permissions (readable only by you).
</details>

<details>
<summary><b>How do I uninstall?</b></summary>

**macOS and Linux**

```sh
rm ~/.local/bin/teveus
rm -rf ~/.config/teveus   # also removes settings and saved keys
```

**Windows (PowerShell)**

```powershell
Remove-Item -Recurse "$env:LOCALAPPDATA\Programs\teveus"
Remove-Item -Recurse "$env:APPDATA\teveus"   # also removes settings and saved keys
```
</details>

## More ways to install

- **Go:** `go install github.com/stawan15/teveus@latest`
- **Manual download:** Download an archive from [Releases](https://github.com/stawan15/teveus/releases)
- **Installer options:** Set `TEVEUS_INSTALL_DIR` or `TEVEUS_VERSION=v0.10.0` before running the installer

## Development

```sh
go build -o teveus . && ./teveus   # build and run from source
go test ./...                       # run tests
docs/record.sh                      # re-record the demo GIF and screenshots
```

Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Lip Gloss](https://github.com/charmbracelet/lipgloss), and [Glamour](https://github.com/charmbracelet/glamour).
See [AGENTS.md](AGENTS.md) for codebase architecture and contributor guidelines.

## Privacy and security

teveus collects no telemetry and runs no backend servers: your prompts go only to the AI provider you selected.
See [PRIVACY.md](PRIVACY.md) for what is sent and stored locally, and [SECURITY.md](SECURITY.md) for safeguards and vulnerability reporting.

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for release notes.

## Legal

- teveus is an independent project, not affiliated with, endorsed by, or sponsored by Anthropic PBC, Google, or any other AI provider. Provider names and logos are trademarks of their respective owners and are used only to describe the providers you can connect.
- Your use of any AI provider is governed by that provider's terms and policies. teveus does not resell, pay for, or route anyone's AI usage; each user supplies their own account or key.
- AI agents can edit and delete files and run commands. Review what you approve and keep your work in version control. teveus is provided "as is", without warranty of any kind, and the authors are not liable for any damage, loss, or cost from using it; see the [license](LICENSE).

## License

[MIT](LICENSE)
