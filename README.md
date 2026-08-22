# OpenPeach

OpenPeach is a Node.js and TypeScript CLI/TUI for reducing verbose Claude Code tool output and inspecting local hook activity.

It has two entry points:

- `openpeach` launches the interactive terminal UI.
- `peach` provides scriptable hook, stats, diagnostics, and local credential commands.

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

Launches the interactive TUI with workspace context, hook status, session statistics, quick commands, and a prompt.

### `peach connect`

Run this inside a Claude Code project to add OpenPeach's project-level `PostToolUse` hook to `.claude/settings.json`.

The hook matches `Bash`, `Read`, and `Grep` output.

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

Use JSON output for scripts and dashboards:

```bash
peach stats --json
```

If no session logs exist, the command prints:

```text
No sessions recorded yet. Run `peach connect` in a project to get started.
```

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

## TUI panels

The TUI includes a History panel showing the five most recent session summaries and a seven-day savings trend comparing the current seven days with the preceding seven days.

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
npm run build
npm run dev
npm run dev:cli
```

The truncation harness uses realistic PostToolUse JSON fixtures in `test/fixtures/` and imports the production truncation function directly.

## License

Apache License 2.0. See [LICENSE](LICENSE).
