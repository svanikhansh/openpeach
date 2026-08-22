import { execFileSync, spawnSync } from 'child_process';

// Gum (charmbracelet/gum) is an optional styling layer for the plain CLI
// output: when it's installed AND stdout is a real terminal (not a pipe, not
// CI) AND color is allowed, command output renders through gum's styles and
// tables. Everywhere else the commands fall back to the exact same plain
// text — so piped output, CI logs, and the test suite are byte-identical
// with or without gum. `--json` and `export` output never passes through gum.

// gum 1.x and 2.x differ: v2's `gum table` is an interactive Bubble Tea app
// unless `--print` is given, and takes column names via `--columns`. The
// wrapper detects the major version once and uses the right flags.
let gumMajor: number | null = null;

function detectGumMajor(): number {
  if (gumMajor === null) {
    try {
      const output = execFileSync('gum', ['--version'], { encoding: 'utf8', timeout: 1500 });
      const match = output.match(/v?(\d+)\./);
      gumMajor = match ? Number(match[1]) : 0;
    } catch {
      gumMajor = 0;
    }
  }
  return gumMajor;
}

export function gumAvailable(): boolean {
  return detectGumMajor() > 0;
}

export function gumEnabled(): boolean {
  return gumAvailable() && Boolean(process.stdout.isTTY) && !process.env.NO_COLOR;
}

export interface GumStyleOptions {
  bold?: boolean;
}

export function gumStyle(text: string, fg?: string, options: GumStyleOptions = {}): string {
  if (!gumEnabled()) return text;
  const args = ['style'];
  if (fg) args.push('--foreground', fg);
  if (options.bold) args.push('--bold');
  args.push(text);
  try {
    const result = spawnSync('gum', args, { encoding: 'utf8', timeout: 3000 });
    return result.status === 0 ? result.stdout.replace(/\n$/, '') : text;
  } catch {
    return text;
  }
}

export function gumTable(header: string[], rows: string[][]): string {
  const major = detectGumMajor();
  if (major <= 0 || !gumEnabled()) return '';
  // Tab-separated cells: formatted numbers contain commas, so "," (gum's
  // default) would split columns.
  const data = rows.map((row) => row.join('\t')).join('\n');
  const args = major >= 2
    ? ['table', '--separator', '\t', '--columns', header.join(','), '--print', '--border', 'rounded']
    : ['table', '--separator', '\t', '--border', 'rounded'];
  // gum 1.x takes the header as the first input row; 2.x takes columns via -c.
  const input = major >= 2 ? `${data}\n` : `${header.join('\t')}\n${data}\n`;
  try {
    const result = spawnSync('gum', args, { input, encoding: 'utf8', timeout: 3000 });
    return result.status === 0 ? result.stdout.replace(/\n$/, '') : '';
  } catch {
    return '';
  }
}
