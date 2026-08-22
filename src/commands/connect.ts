import { Command } from 'commander';
import { promises as fs } from 'fs';
import path from 'path';
import os from 'os';
import { brand, formatError, icons, palette } from '../brand.js';
import { gumEnabled, gumStyle } from '../lib/gum.js';

export const OPENPEACH_MATCHER = 'Bash|Read|Grep';
export const OPENPEACH_COMMAND = 'peach hook posttooluse';

export interface ConnectResult {
  connected: boolean;
  alreadyConnected: boolean;
  message: string;
}

export interface SettingsFile {
  hooks?: {
    PostToolUse?: Array<{
      matcher: string;
      hooks: Array<{
        type: string;
        command: string;
      }>;
    }>;
  };
}

export async function connectProject(cwd = process.cwd()): Promise<ConnectResult> {
    const claudeDir = path.join(cwd, '.claude');
    const settingsPath = path.join(claudeDir, 'settings.json');

    // Check if .claude directory exists
    let hasClaudeDir = false;
    try {
      const stat = await fs.stat(claudeDir);
      hasClaudeDir = stat.isDirectory();
    } catch {
      hasClaudeDir = false;
    }

    if (!hasClaudeDir) {
      return {
        connected: false,
        alreadyConnected: false,
        message: 'No .claude directory found. Run `claude init` or create .claude/ first.',
      };
    }

    // Read existing settings or create new
    let settings: SettingsFile = {};
    try {
      const content = await fs.readFile(settingsPath, 'utf8');
      settings = JSON.parse(content);
    } catch {
      settings = {};
    }

    // Initialize hooks structure if needed
    if (!settings.hooks) settings.hooks = {};
    if (!settings.hooks.PostToolUse) settings.hooks.PostToolUse = [];

    // Check if our hook already exists
    const existingEntry = settings.hooks.PostToolUse.find(
      (entry) => entry.matcher === OPENPEACH_MATCHER
    );

    let alreadyConnected = false;
    if (existingEntry) {
      const hasOurHook = existingEntry.hooks.some(
        (h) => h.type === 'command' && h.command === OPENPEACH_COMMAND
      );
      if (hasOurHook) {
        alreadyConnected = true;
      }
    }

    if (alreadyConnected) {
      return {
        connected: true,
        alreadyConnected: true,
        message: 'OpenPeach hook is already connected in this project.',
      };
    }

    // Add our hook entry
    if (existingEntry) {
      // Merge into existing matcher entry
      existingEntry.hooks.push({ type: 'command', command: OPENPEACH_COMMAND });
    } else {
      // Create new matcher entry
      settings.hooks.PostToolUse.push({
        matcher: OPENPEACH_MATCHER,
        hooks: [{ type: 'command', command: OPENPEACH_COMMAND }],
      });
    }

    // Write back settings
    await fs.mkdir(claudeDir, { recursive: true });
    await fs.writeFile(settingsPath, JSON.stringify(settings, null, 2));

    return {
      connected: true,
      alreadyConnected: false,
      message: 'OpenPeach hook connected successfully. Start Claude Code to activate it.',
    };
}

async function isFirstRun(): Promise<boolean> {
  try {
    await fs.stat(path.join(os.homedir(), '.openpeach'));
    return false;
  } catch {
    return true;
  }
}

async function markFirstRunComplete(): Promise<void> {
  await fs.mkdir(path.join(os.homedir(), '.openpeach'), { recursive: true });
}

export const connectCommand = new Command('connect')
  .description('Connect OpenPeach hooks to current Claude Code project')
  .option('--json', 'Print machine-readable JSON')
  .action(async (options: { json?: boolean }) => {
    let result: ConnectResult;
    try {
      result = await connectProject();
    } catch {
      const failure = { connected: false, alreadyConnected: false, message: 'Failed to update .claude/settings.json.' };
      console.log(options.json ? JSON.stringify(failure, null, 2) : formatError(failure.message, 'Check the file permissions and try again.'));
      process.exitCode = 1;
      return;
    }

    if (!result.connected) {
      console.log(options.json ? JSON.stringify(result, null, 2) : formatError('No .claude directory found.', 'Run `claude init` or create .claude/ first.'));
      process.exitCode = 1;
      return;
    }

    if (options.json) {
      console.log(JSON.stringify(result, null, 2));
      return;
    }

    const g = gumEnabled();
    if (result.alreadyConnected) {
      console.log(g ? gumStyle(`${icons.connected} ${result.message}`, palette.warning, { bold: true }) : brand.connected(result.message));
    } else {
      console.log(g ? gumStyle(`${icons.success} ${result.message}`, palette.success, { bold: true }) : brand.success(result.message));
    }
    console.log(g ? gumStyle(`  Matcher: ${OPENPEACH_MATCHER}`, palette.muted) : brand.indent(`Matcher: ${OPENPEACH_MATCHER}`));
    console.log(g ? gumStyle(`  Command: ${OPENPEACH_COMMAND}`, palette.muted) : brand.indent(`Command: ${OPENPEACH_COMMAND}`));
    console.log(g ? gumStyle('  Scope: Project-level (.claude/settings.json)', palette.muted) : brand.indent('Scope: Project-level (.claude/settings.json)'));

    // First use of OpenPeach overall: show a one-time welcome, then record
    // that ~/.openpeach exists so later connects skip it.
    if (await isFirstRun()) {
      await markFirstRunComplete();
      console.log('');
      const firstRun = `${icons.bullet} First run: the hook is now watching Bash, Read, and Grep output in this project.`;
      const next = `${icons.bullet} Next: run \`peach doctor\` to verify, then \`peach stats\` after some usage.`;
      console.log(g ? gumStyle(firstRun, palette.muted) : brand.muted(firstRun));
      console.log(g ? gumStyle(next, palette.muted) : brand.muted(next));
    }
  });