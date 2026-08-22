# OpenPeach

OpenPeach is a Node.js and TypeScript CLI/TUI for reducing verbose Claude Code tool output and inspecting local hook activity.

It has two entry points:

- `openpeach` launches the interactive terminal UI.
- `peach` provides scriptable hook, stats, diagnostics, export, and local credential commands.

## Requirements

- Node.js 18 or newer
- Claude Code 2.1.121 or newer for `updatedToolOutput` support

## Installation

Install the published package globally:

```bash
npm install -g openpeach
```

Or use another supported package manager:

```bash
pnpm install -g openpeach
yarn global add openpeach
```

The repository also includes shell and PowerShell installers:

```bash
curl -fsSL https://raw.githubusercontent.com/svanikhansh/OpenPeach/main/install.sh | sh
```

```powershell
irm https://raw.githubusercontent.com/svanikhansh/OpenPeach/main/install.ps1 | iex
```

## Commands

### `openpeach`

Launches the interactive TUI. See [TUI](#tui) below for tabs, the command palette, and keyboard navigation.

### `peach connect`

Run this inside a Claude Code project to add OpenPeach's project-level `PostToolUse` hook to `.claude/settings.json`.

The hook matches `Bash`, `Read`, and `Grep` output.

On genuinely first use (when `~/.openpeach/` does not exist yet), a one-time welcome block explains what the hook does and what to try next. It is not shown again on later connects in other projects.

### `peach disconnect`

Removes only OpenPeach's `PostToolUse` hook entry from the current project's `.claude/settings.json`; unrelated settings and hooks remain unchanged. If it is already absent, the command reports that without failing.

### `peach status`

Prints one scriptable line with connection state, today's intervention count, and today's estimated tokens saved.

### `peach sessions`

Lists recent session logs, newest first, with a shortened session ID, date, intervention count, and tokens saved. Limit the output with `peach sessions --limit 5`.

### `peach clean`

Preview old session logs without deleting them:

```bash
peach clean --older-than 30
```

The default is a dry run. Add `--yes` to delete the listed files.

### `peach stats`

Aggregates existing intervention logs from `~/.openpeach/sessions/*.jsonl` and prints a plain-text table with all-time and last-seven-days totals, averages, and per-tool breakdowns.

### `peach export`

Generates a shareable savings report (the "show your team what OpenPeach saved" artifact) as a standalone Markdown or JSON file, reusing the same session statistics engine as `peach stats`.

```bash
# Markdown to stdout (default)
peach export

# JSON to stdout
peach export --format json

# Write to a file
peach export --format md --out savings-report.md
peach export --format json --out savings-report.json
```

If no session logs exist, the command prints a notice and exits non-zero.

### `peach doctor`

Checks the local environment without requiring a live Claude Code session. It verifies Node.js, Claude Code availability and version, project `.claude` configuration, the OpenPeach hook, both installed binaries, and writable OpenPeach storage.

### `peach login`, `peach logout`, `peach whoami`

These commands are local-only authentication placeholders. They do not contact a backend and the generated token is not a security boundary.

```bash
peach login
peach whoami
peach logout
```

`peach login` writes `{ token, tier: "free", createdAt }` to `~/.openpeach/credentials.json`. The hook records the current tier in each intervention log, but tier does not change truncation behavior yet.

### `peach hook posttooluse`

Internal hook handler invoked by Claude Code after matching tool calls. Users normally configure it with `peach connect` and do not run it manually.

## Global flags

Every command with human-readable output accepts `--json` for machine-parseable output — `status`, `doctor`, `sessions`, `connect`, `disconnect`, and `stats` all emit valid JSON when requested.

```bash
peach status --json
peach doctor --json
peach sessions --json
```

`peach --version` doubles as a fast one-line environment check. It reports the OpenPeach version, the detected Claude Code version, and whether it meets the minimum required for `updatedToolOutput` support:

```bash
peach --version
# OpenPeach 0.2.0 ・ Claude Code 2.1.240 ・ minimum ok (needs >= 2.1.121)
```

`peach --help` (or `peach help`) prints the grouped, branded command reference with Setup, Usage, and Account sections. The same content is browsable inside the TUI's Help tab.

## Color

OpenPeach respects the `NO_COLOR` environment variable and a `--no-color` flag. When either is set, all brand colors and gradients fall back to plain text; icons (`✓ ✗ ⚠ ● ○ → ・`) still render uncolored. This matters for CI logs, piped output, and non-interactive shells.

```bash
NO_COLOR=1 peach doctor
peach --no-color doctor
```

## TUI

The TUI is organized into three tabs, with the active tab highlighted in the header bar:

- **Overview** (default): banner, connection status, and the seven-day savings trend
- **History**: the five most recent session summaries
- **Help**: the same grouped command reference as `peach --help`, browsable without leaving the TUI

Keyboard navigation:

- `Tab` / `Shift+Tab` — cycle forward/backward through tabs
- `Ctrl+C` / `Ctrl+D` — exit (both restore the terminal cleanly)
- `Ctrl+R` — refresh workspace status

### Command palette

Typing `/` in the prompt opens a filterable command palette: typed characters filter the command list live (prefix match on command name), arrow keys navigate, and Enter executes the selection. The numbered fast paths (`1`–`8`) still run commands directly.

## Hook behavior

For matching tool output over 2,000 characters, the hook:

1. Applies character-budget truncation with head and tail sections.
2. Preserves important error, failure, assertion, traceback, and diff lines with context.
3. Caps preserved anchor blocks to keep output bounded.
4. Returns the result through `hookSpecificOutput.updatedToolOutput`.
5. Logs intervention metadata to `~/.openpeach/sessions/<session_id>.jsonl`.

## Development

```bash
npm install
npm run typecheck
npm test
npm run verify
npm run build
npm run dev
npm run dev:cli
```

The truncation harness uses realistic PostToolUse JSON fixtures in `test/fixtures/` and imports the production truncation function directly. The command suite spawns the built binary end-to-end, and the render suite asserts TUI tabs, palette filtering, the startup reveal, and NO_COLOR behavior.

## License

Apache License 2.0. See [LICENSE](LICENSE).
