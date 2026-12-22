# Privacy

teveus is a program that runs on your computer. It has no servers, no accounts, and no telemetry: it doesn't collect analytics, crash reports or usage data. The author receives nothing from your use of it. The one thing it does on its own is ask GitHub, at most once a day, whether a newer version exists (see below; you can turn it off).

What does leave your computer goes to services **you** choose, under **their** terms.

## What is sent, and to whom

| When | What is sent | To |
|---|---|---|
| You use teveus | Your messages, images you attach, the contents of files and command output the model reads while working, and (for OpenCode) a stable session ID | The AI provider whose model you picked (OpenAI, Anthropic, Google, OpenRouter, OpenCode, …), under that provider's terms. Local models (Ollama, LM Studio) stay on your machine. |
| teveus starts | A request for the list of models | Each provider you've connected |
| The model uses **WebFetch** (you approve it) | A request for that web address | That website |
| The model uses **WebSearch** (you approve it) | The search words | Brave Search or Tavily, whichever key you connected |
| The model uses an **MCP** tool | Whatever that tool is given | The MCP server you configured (a program on your computer, or the address you set) |
| You log in to **OpenRouter** in the browser | A one-time login exchange | openrouter.ai |
| teveus starts (at most once a day) | A request for the latest version number, with the app name and version as the user agent | GitHub (api.github.com). Turn it off in `/settings` → Check for updates, or with `"noUpdateCheck": true`. Builds from source never check. |
| You choose **Update now**, or run an installer (`install.sh` / `install.ps1`) | A download request | GitHub |

Nothing else is sent. Your clipboard is only read when you press `ctrl+v`, and only written when you copy.

Which reasoning effort each model accepted is kept in `~/.config/teveus/effort.json` (readable only by you) so a refusal is paid once rather than every request.

## What is stored on your computer

Everything lives in `~/.config/teveus/` (on Windows, `%AppData%\teveus\`; `TEVEUS_CONFIG` moves it). Files are readable only by your user account.

| File | Contents | Kept |
|---|---|---|
| `auth.json` | API keys you saved with `/login` | Until you `/logout` |
| `settings.json` | Your preferences, and when the last update check ran | Always |
| `history.json` | Your last 500 prompts, for the ↑ key (keys you pasted are masked) | Until `/purge` |
| `sessions/` | Conversations (text and images), for `/resume`; API keys and passwords are masked before they are written | 30 days, then deleted (`"keepSessionsDays"` in settings; `-1` keeps them) |
| `permissions.json` | Allow/deny rules you saved | Until you remove them (`/permissions`) |
| `hooks.json` | Commands you set to run around tool calls (`/hooks`) | Always |
| `trusted-folders.json` | Folders you said you trust | Always |
| `mcp-approved.json` | Which projects' MCP servers you approved | Always |
| `mcp-disabled.json` | Which project MCP servers you switched off locally (the repo's `.mcp.json` is not changed) | Always |
| `models.json` | Cached model lists from connected providers (names, context window, prices — no keys), so startup shows models immediately | Always |
| `mcp.json` | The MCP servers you added yourself, including any token you entered for one, or one obtained by signing in with OAuth (`/mcp`). Written 0600 in the config directory; a project's `.mcp.json` is never written to | Always |

`/purge` deletes the saved conversations and prompt history at once. Deleting the folder removes everything, including keys.

teveus's own tools never read `auth.json` or other credential files (SSH keys, cloud credentials, other apps' logins), even if a model asks them to.

Commands, background jobs, hooks and MCP servers start without the credential variables from your shell (`*_API_KEY`, `*_TOKEN`, `*_SECRET`, `*_PASSWORD`, `AWS_*` and the like). An MCP server still gets exactly the variables its own configuration gives it. This doesn't apply to anything you run yourself outside teveus, and it isn't a sandbox: a command you approve runs with your account's permissions.

Conversations and prompt history are passed through a redactor before they are written. It catches the key shapes it knows and the exact keys teveus holds; a secret it doesn't recognise can still be stored, so review saved files before you share them.

## Changes

If a future version sends anything new, this page will say so before that version ships.
