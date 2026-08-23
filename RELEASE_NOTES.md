# OpenPeach 1.0.0

**Full Go rewrite with feed/canvas TUI redesign**

## What's New

### Complete Go Rewrite
OpenPeach has been rewritten from the ground up in Go. The Node.js/TypeScript runtime is gone — the `peach` CLI and TUI now ship as a single compiled binary. No Node.js required.

### Feed/Canvas TUI
The tab-based layout (Overview, History, Help) has been replaced with a **single-feed canvas** design:

- **Live feed** — intervention entries, command output, and status messages scroll in a viewport in the center of the screen
- **Slash-command palette** — type `/` to open a filterable list of commands (connect, status, sessions, stats, hooks, help, clear)
- **Persistent prompt** — a text input at the bottom for typing commands directly
- **Auto-collapsing banner** — the "Welcome to OpenPeach" wordmark scrolls out of view as the feed fills
- **One-line status bar** — connection state, today's interventions, and token savings always visible at the bottom

### Truncation Engine (Go)
The PostToolUse truncation logic has been ported to Go with full parity against the TypeScript 0.2.0 baseline:

- Character-budget truncation (head/tail) for outputs exceeding 2000 characters
- Anchor-line preservation for errors, failures, diff changes, and diff headers
- 15-block anchor limit with 2-line context window
- Structured test suite with real-world fixtures (pytest, git diff, grep, JSON dumps, build output)

## Improvements

- **Banner reveal** — gradient wordmark animates character-by-character on startup
- **Version bumped to 1.0.0** — marks the stable Go-native release
- **Simplified installers** — `install.sh` and `install.ps1` now download a single Go binary

## Commands

| Command | Description |
|---------|-------------|
| `peach connect` | Connect PostToolUse hook to current project |
| `peach disconnect` | Remove hooks from current project |
| `peach hook posttooluse` | Truncate verbose tool output (invoked by Claude Code) |
| `peach status` | Show connection and today's savings |
| `peach stats` | Show aggregate session statistics |
| `peach sessions` | List recent intervention sessions |
| `peach export` | Generate shareable savings report |
| `peach clean` | Delete old session logs |
| `peach doctor` | Check local environment |

## TUI Slash Commands

| Key | Action |
|-----|--------|
| `/` or `:` | Open slash-command palette |
| `/connect` | Connect hooks to current project |
| `/disconnect` | Remove hooks from current project |
| `/status` | Show connection and today's savings |
| `/sessions` | List recent intervention sessions |
| `/stats` | Show aggregate session statistics |
| `/hooks` | Show active hook configuration |
| `/help` | Show available commands |
| `/clear` | Clear the feed |
| `Ctrl+C` / `Ctrl+D` | Exit |
| `Alt+R` | Refresh session data |

## Breaking Changes

- The tab-based TUI (Overview, History, Help tabs) is removed. All functionality is now accessible via slash commands in the single-feed canvas.
- The Node.js/TypeScript TUI is no longer maintained. The Go binary is the only supported runtime.

## Upgrading

```bash
npm install -g openpeach@1.0.0
# or
peach --version  # verify 1.0.0
```

No migration needed — hook configuration in `.claude/settings.json` is unchanged.
