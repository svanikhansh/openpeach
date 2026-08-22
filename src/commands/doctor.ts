import { Command } from 'commander';
import { promises as fs } from 'fs';
import os from 'os';
import path from 'path';
import { execFileSync } from 'child_process';
import { brand, formatError, icons, palette } from '../brand.js';
import { gumEnabled, gumStyle } from '../lib/gum.js';

const REQUIRED_NODE_MAJOR = 18;
const REQUIRED_CLAUDE_VERSION = [2, 1, 121] as const;
const OUR_MATCHER = 'Bash|Read|Grep';
const OUR_COMMAND = 'peach hook posttooluse';

interface SettingsFile {
  hooks?: {
    PostToolUse?: unknown;
  };
}

export interface CheckResult {
  name: string;
  passed: boolean;
  detail: string;
  fix?: string;
}

export interface DoctorDependencies {
  nodeVersion?: string;
  cwd?: string;
  homeDir?: string;
  resolveCommand?: (command: string) => string | null;
  runVersionCommand?: (command: string) => string | null;
  claudeVersionOutput?: string | null;
  claudeResolvedOverride?: boolean;
  claudeVersionPassedOverride?: boolean;
  settingsValidOverride?: boolean;
  hookPassedOverride?: boolean;
  stat?: (filePath: string) => Promise<{ isDirectory(): boolean }>;
  readFile?: (filePath: string) => Promise<string>;
  checkWritable?: (directory: string) => Promise<boolean>;
}

export function resolveCommand(command: string): string | null {
  try {
    const resolver = process.platform === 'win32' ? 'where.exe' : 'which';
    return execFileSync(resolver, [command], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).trim() || null;
  } catch {
    return null;
  }
}

export function runVersionCommand(command: string): string | null {
  try {
    return execFileSync(command, ['--version'], { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).trim() || null;
  } catch {
    return null;
  }
}

export function parseVersion(value: string): [number, number, number] | null {
  const match = value.match(/(?:^|\s)v?(\d+)\.(\d+)\.(\d+)(?:\s|$)/);
  return match ? [Number(match[1]), Number(match[2]), Number(match[3])] : null;
}

export function isVersionAtLeast(actual: [number, number, number], required: readonly [number, number, number]): boolean {
  for (let index = 0; index < required.length; index++) {
    if (actual[index] !== required[index]) return actual[index] > required[index];
  }
  return true;
}

export function hookIsWellFormed(settings: unknown): boolean {
  if (!settings || typeof settings !== 'object') return false;
  const candidate = settings as SettingsFile;
  if (!candidate.hooks || typeof candidate.hooks !== 'object' || !Array.isArray(candidate.hooks.PostToolUse)) {
    return false;
  }

  return candidate.hooks.PostToolUse.some((entry) => {
    if (!entry || typeof entry !== 'object') return false;
    const hookEntry = entry as { matcher?: unknown; hooks?: unknown };
    if (hookEntry.matcher !== OUR_MATCHER || !Array.isArray(hookEntry.hooks)) return false;

    return hookEntry.hooks.some((hook) => {
      if (!hook || typeof hook !== 'object') return false;
      const commandHook = hook as { type?: unknown; command?: unknown };
      return commandHook.type === 'command' && commandHook.command === OUR_COMMAND;
    });
  });
}

async function checkWritable(directory: string): Promise<boolean> {
  const probePath = path.join(directory, `.doctor-${process.pid}-${Date.now()}`);
  try {
    await fs.mkdir(directory, { recursive: true });
    await fs.writeFile(probePath, '');
    await fs.unlink(probePath);
    return true;
  } catch {
    try {
      await fs.unlink(probePath);
    } catch {
      // Probe may not have been created.
    }
    return false;
  }
}

type RuntimeDoctorDependencies = {
  nodeVersion: string;
  cwd: string;
  homeDir: string;
  resolveCommand: (command: string) => string | null;
  runVersionCommand: (command: string) => string | null;
  stat: (filePath: string) => Promise<{ isDirectory(): boolean }>;
  readFile: (filePath: string) => Promise<string>;
  checkWritable: (directory: string) => Promise<boolean>;
};

function defaultDependencies(): RuntimeDoctorDependencies {
  return {
    nodeVersion: process.versions.node,
    cwd: process.cwd(),
    homeDir: os.homedir(),
    resolveCommand,
    runVersionCommand,
    stat: async (filePath) => fs.stat(filePath),
    readFile: async (filePath) => fs.readFile(filePath, 'utf8'),
    checkWritable,
  };
}

export async function collectChecks(overrides: DoctorDependencies = {}): Promise<CheckResult[]> {
  const dependencies = { ...defaultDependencies(), ...overrides } as RuntimeDoctorDependencies;
  const checks: CheckResult[] = [];
  const nodeVersion = parseVersion(dependencies.nodeVersion);
  const nodePassed = Boolean(nodeVersion && nodeVersion[0] >= REQUIRED_NODE_MAJOR);
  checks.push({
    name: 'Node.js >= 18',
    passed: nodePassed,
    detail: `Node.js ${dependencies.nodeVersion}`,
    fix: 'Install Node.js 18 or newer and restart your shell.',
  });

  const claudePath = dependencies.resolveCommand('claude');
  const claudeVersionOutput = overrides.claudeVersionOutput !== undefined
    ? overrides.claudeVersionOutput
    : claudePath ? dependencies.runVersionCommand('claude') : null;
  const claudeResolved = overrides.claudeResolvedOverride ?? Boolean(claudePath && claudeVersionOutput);
  checks.push({
    name: 'Claude Code resolves and --version succeeds',
    passed: claudeResolved,
    detail: claudeResolved ? `${claudePath} ${icons.bullet} ${claudeVersionOutput}` : 'claude was not found or --version failed',
    fix: 'Install Claude Code and ensure `claude` is on PATH.',
  });

  const claudeVersion = claudeVersionOutput ? parseVersion(claudeVersionOutput) : null;
  const versionPassed = overrides.claudeVersionPassedOverride ?? Boolean(claudeVersion && isVersionAtLeast(claudeVersion, REQUIRED_CLAUDE_VERSION));
  checks.push({
    name: 'Claude Code >= 2.1.121',
    passed: versionPassed,
    detail: claudeVersion ? `Detected ${claudeVersion.join('.')}` : 'Could not parse `claude --version`',
    fix: 'Upgrade Claude Code to 2.1.121 or newer; older versions may ignore updatedToolOutput.',
  });

  const claudeDir = path.join(dependencies.cwd, '.claude');
  let hasClaudeDir = false;
  try {
    hasClaudeDir = (await dependencies.stat(claudeDir)).isDirectory();
  } catch {
    hasClaudeDir = false;
  }
  checks.push({
    name: 'Current directory has .claude/',
    passed: hasClaudeDir,
    detail: hasClaudeDir ? claudeDir : 'Missing .claude/ in the current directory',
    fix: 'Run `claude init` in this project or create a .claude/ directory.',
  });

  const settingsPath = path.join(claudeDir, 'settings.json');
  let settings: unknown = null;
  let settingsValid = false;
  try {
    settings = JSON.parse(await dependencies.readFile(settingsPath)) as unknown;
    settingsValid = Boolean(settings && typeof settings === 'object');
  } catch {
    settingsValid = false;
  }
  const effectiveSettingsValid = overrides.settingsValidOverride ?? settingsValid;
  const hookPassed = overrides.hookPassedOverride ?? (effectiveSettingsValid && hookIsWellFormed(settings));
  checks.push({
    name: '.claude/settings.json is valid JSON',
    passed: effectiveSettingsValid,
    detail: effectiveSettingsValid ? settingsPath : 'Missing or invalid JSON settings file',
    fix: 'Create a valid JSON file at .claude/settings.json.',
  });
  checks.push({
    name: 'OpenPeach PostToolUse hook is configured',
    passed: hookPassed,
    detail: hookPassed ? `Matcher Bash|Read|Grep ${icons.bullet} command peach hook posttooluse` : 'Expected OpenPeach PostToolUse entry was not found',
    fix: 'Run `peach connect` from the Claude Code project directory.',
  });

  const peachPath = dependencies.resolveCommand('peach');
  const openPeachPath = dependencies.resolveCommand('openpeach');
  const binariesPassed = Boolean(peachPath && openPeachPath);
  checks.push({
    name: 'peach and openpeach resolve on PATH',
    passed: binariesPassed,
    detail: binariesPassed ? `${peachPath} ${icons.bullet} ${openPeachPath}` : 'peach or openpeach was not found on PATH',
    fix: 'Install OpenPeach globally or add its npm bin directory to PATH.',
  });

  const openPeachDir = path.join(dependencies.homeDir, '.openpeach');
  const writable = await dependencies.checkWritable(openPeachDir);
  checks.push({
    name: '~/.openpeach/ is writable',
    passed: writable,
    detail: writable ? openPeachDir : `Cannot write to ${openPeachDir}`,
    fix: 'Create ~/.openpeach and fix its ownership or permissions.',
  });

  return checks;
}

export const doctorCommand = new Command('doctor')
  .description('Check the local OpenPeach and Claude Code environment')
  .option('--json', 'Print machine-readable JSON')
  .action(async (options: { json?: boolean }) => {
    const checks = await collectChecks();
    const passed = checks.filter((check) => check.passed).length;

    if (options.json) {
      console.log(JSON.stringify({ checks, summary: { passed, total: checks.length } }, null, 2));
      if (passed !== checks.length) process.exitCode = 1;
      return;
    }

    const g = gumEnabled();
    for (const check of checks) {
      if (check.passed) {
        console.log(g
          ? gumStyle(`${icons.success} ${check.name}: ${check.detail}`, palette.success)
          : brand.success(`${check.name}: ${check.detail}`));
      } else {
        console.log(g
          ? gumStyle(`${icons.failure} ${check.name}: ${check.detail}`, palette.error)
          : formatError(`${check.name}: ${check.detail}`, check.fix));
        if (g && check.fix) {
          console.log(gumStyle(`  Fix: ${check.fix}`, palette.muted));
        }
      }
    }

    console.log(passed === checks.length
      ? (g ? gumStyle(`${icons.success} All checks passed — ready to use.`, palette.success) : brand.success('All checks passed — ready to use.'))
      : (g ? gumStyle(`${icons.warning} ${passed}/${checks.length} checks passed`, palette.warning) : brand.warning(`${passed}/${checks.length} checks passed`)));
    if (passed !== checks.length) process.exitCode = 1;
  });
