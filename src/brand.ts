import chalk from 'chalk';
import gradient from 'gradient-string';

// Color control: NO_COLOR is honored by chalk automatically, and this flag
// backs the CLI's --no-color option. Both force color/gradient helpers to
// fall back to plain text while keeping the canonical icons.
let colorEnabled = true;

export function setColorEnabled(enabled: boolean): void {
  colorEnabled = enabled;
  if (!enabled) {
    chalk.level = 0;
  }
}

function colorAllowed(): boolean {
  return colorEnabled && !process.env.NO_COLOR;
}

// ── Palette ────────────────────────────────────────────────────────────────
// The four-tone peach ramp — the OpenPeach identity. Semantic keys map onto
// the ramp by depth: deepest #FF9A86 for emphasis/focus, #FFB399 for
// secondary states, #FFD6A6 for subdued text, cream #FFF0BE for highlights.
export const palette = {
  primary: '#FF9A86',
  secondary: '#FFB399',
  success: '#FFB399',
  warning: '#FFD6A6',
  error: '#FF9A86',
  muted: '#FFD6A6',
  accent: '#FFF0BE',
  surface: '#FFF0BE',
  pink: '#FFB399',
  neutral: '#FFD6A6',
} as const;

// ── Named gradients ────────────────────────────────────────────────────────
// One place for gradient definitions instead of one-off calls per component.
export type Gradient = (text: string) => string;

const gradientPrimary = gradient([palette.accent, palette.surface, palette.secondary, palette.primary]);
const gradientSubtle = gradient([palette.surface, palette.primary]);

export const gradients: { primary: Gradient; subtle: Gradient } = {
  primary: (text) => (colorAllowed() ? gradientPrimary(text) : text),
  subtle: (text) => (colorAllowed() ? gradientSubtle(text) : text),
};

// ── Canonical icons ────────────────────────────────────────────────────────
// The ONLY symbols used for status, state, and list markers across the codebase.
export const icons = {
  success: '✓',
  failure: '✗',
  warning: '⚠',
  connected: '●',
  disconnected: '○',
  arrow: '→',
  bullet: '・',
} as const;

// ── Spacing ────────────────────────────────────────────────────────────────
export const spacing = {
  indent: '  ',
  sectionGap: '\n',
} as const;

// ── Shared error formatting ────────────────────────────────────────────────
// Single source of truth for every error path: what failed, then a one-line
// fix hint. Same icon, same structure everywhere (CLI and TUI).
export function formatError(subject: string, fix?: string): string {
  const line = `${icons.failure} ${subject}`;
  return fix ? `${line}\n${spacing.indent}Fix: ${fix}` : line;
}

// ── CLI text helpers (chalk-based, for plain command output) ───────────────
export const brand = {
  success: (text: string) => chalk.hex(palette.success)(`${icons.success} ${text}`),
  failure: (text: string) => chalk.hex(palette.error)(`${icons.failure} ${text}`),
  warning: (text: string) => chalk.hex(palette.warning)(`${icons.warning} ${text}`),
  connected: (text: string) => chalk.hex(palette.success)(`${icons.connected} ${text}`),
  disconnected: (text: string) => chalk.hex(palette.muted)(`${icons.disconnected} ${text}`),
  arrow: (text: string) => chalk.hex(palette.primary)(`${icons.arrow} ${text}`),
  bullet: (text: string) => chalk.hex(palette.muted)(`${icons.bullet} ${text}`),
  muted: (text: string) => chalk.hex(palette.muted)(text),
  accent: (text: string) => chalk.hex(palette.accent)(text),
  primary: (text: string) => chalk.hex(palette.primary)(text),
  secondary: (text: string) => chalk.hex(palette.secondary)(text),
  // 2-space indent for sub-items, per typography rules.
  indent: (text: string) => chalk.hex(palette.muted)(`${spacing.indent}${text}`),
};
