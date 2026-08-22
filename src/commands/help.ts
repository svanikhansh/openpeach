import { brand, gradients, icons, spacing } from '../brand.js';
import { isVersionAtLeast, parseVersion, resolveCommand, runVersionCommand } from './doctor.js';

const VERSION = '0.2.0';
const REQUIRED_CLAUDE_VERSION = [2, 1, 121] as const;

interface CommandEntry {
  name: string;
  description: string;
}

const SECTIONS: Array<{ title: string; commands: CommandEntry[] }> = [
  {
    title: 'Setup',
    commands: [
      { name: 'connect', description: 'Connect OpenPeach hooks to the current project' },
      { name: 'disconnect', description: 'Remove OpenPeach hooks from the current project' },
      { name: 'doctor', description: 'Check the local OpenPeach and Claude Code environment' },
    ],
  },
  {
    title: 'Usage',
    commands: [
      { name: 'export', description: 'Generate a shareable savings report (md or json)' },
      { name: 'status', description: "Show connection and today's savings in one line" },
      { name: 'stats', description: 'Show aggregate session statistics' },
      { name: 'sessions', description: 'List recent intervention sessions' },
      { name: 'clean', description: 'Delete old session logs' },
    ],
  },
  {
    title: 'Account',
    commands: [
      { name: 'login', description: 'Create local placeholder credentials' },
      { name: 'logout', description: 'Remove local placeholder credentials' },
      { name: 'whoami', description: 'Show local credential status' },
    ],
  },
];

const OPTIONS: CommandEntry[] = [
  { name: '-h, --help', description: 'Show this help' },
  { name: '-V, --version', description: 'Show the version and Claude Code status' },
  { name: '--no-color', description: 'Disable colored output' },
];

// Shared plain-text help used by the TUI Help tab and as the basis for the
// branded CLI help.
export function getHelpLines(): string[] {
  const lines: string[] = [
    `OpenPeach ${VERSION}`,
    'Token-aware hooks for Claude Code. Run `openpeach` to launch the TUI.',
  ];
  for (const section of SECTIONS) {
    lines.push('', section.title);
    for (const entry of section.commands) {
      lines.push(`${spacing.indent}${entry.name.padEnd(14)}${entry.description}`);
    }
  }
  lines.push('', 'Options');
  for (const entry of OPTIONS) {
    lines.push(`${spacing.indent}${entry.name.padEnd(14)}${entry.description}`);
  }
  lines.push('', `${icons.bullet} Internal: hook posttooluse is invoked by Claude Code — no manual use needed.`);
  return lines;
}

export function printHelp(): void {
  const lines = getHelpLines();
  console.log(gradients.primary(lines[0]));
  console.log(brand.muted(lines[1]));
  for (const section of SECTIONS) {
    console.log('');
    console.log(brand.primary(section.title));
    for (const entry of section.commands) {
      console.log(`${spacing.indent}${brand.accent(entry.name.padEnd(14))}${brand.muted(entry.description)}`);
    }
  }
  console.log('');
  console.log(brand.primary('Options'));
  for (const entry of OPTIONS) {
    console.log(`${spacing.indent}${brand.accent(entry.name.padEnd(14))}${brand.muted(entry.description)}`);
  }
  console.log('');
  console.log(brand.muted(`${icons.bullet} Internal: hook posttooluse is invoked by Claude Code — no manual use needed.`));
}

// Fast one-line environment check: OpenPeach version plus the detected
// Claude Code version and whether it meets the minimum. Reuses doctor's
// version-detection logic directly.
export function printVersion(): void {
  const claudePath = resolveCommand('claude');
  const versionOutput = claudePath ? runVersionCommand('claude') : null;
  const parsed = versionOutput ? parseVersion(versionOutput) : null;
  const meetsMinimum = parsed ? isVersionAtLeast(parsed, REQUIRED_CLAUDE_VERSION) : false;
  const versionText = parsed ? parsed.join('.') : 'not found';
  const status = meetsMinimum ? brand.success('met') : brand.warning('NOT met');
  console.log(`OpenPeach ${VERSION} ${icons.bullet} Claude Code ${versionText} ${icons.bullet} minimum ${status} (needs >= ${REQUIRED_CLAUDE_VERSION.join('.')})`);
}
