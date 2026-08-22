import { Command } from 'commander';
import { promises as fs } from 'fs';
import path from 'path';
import { brand, icons, palette } from '../brand.js';
import { gumEnabled, gumStyle } from '../lib/gum.js';
import { OPENPEACH_COMMAND, OPENPEACH_MATCHER, SettingsFile } from './connect.js';

export interface DisconnectResult {
  disconnected: boolean;
  removedHooks: number;
  message: string;
}

export async function disconnectProject(cwd = process.cwd()): Promise<DisconnectResult> {
  const settingsPath = path.join(cwd, '.claude', 'settings.json');
  let settings: SettingsFile;

  try {
    settings = JSON.parse(await fs.readFile(settingsPath, 'utf8')) as SettingsFile;
  } catch {
    return {
      disconnected: false,
      removedHooks: 0,
      message: 'OpenPeach hook is not connected in this project (settings.json was not found or is invalid).',
    };
  }

  const postToolUse = settings.hooks?.PostToolUse;
  if (!Array.isArray(postToolUse)) {
    return {
      disconnected: false,
      removedHooks: 0,
      message: 'OpenPeach hook is not connected in this project.',
    };
  }

  let removedHooks = 0;
  const nextPostToolUse = postToolUse
    .map((entry) => {
      if (!entry || typeof entry !== 'object' || entry.matcher !== OPENPEACH_MATCHER || !Array.isArray(entry.hooks)) return entry;

      const remainingHooks = entry.hooks.filter((hook) => {
        const isOpenPeachHook = hook.type === 'command' && hook.command === OPENPEACH_COMMAND;
        if (isOpenPeachHook) removedHooks++;
        return !isOpenPeachHook;
      });

      return remainingHooks.length > 0 ? { ...entry, hooks: remainingHooks } : null;
    })
    .filter((entry): entry is NonNullable<typeof entry> => entry !== null);

  if (removedHooks === 0) {
    return {
      disconnected: false,
      removedHooks: 0,
      message: 'OpenPeach hook is not connected in this project.',
    };
  }

  const nextSettings: SettingsFile = {
    ...settings,
    hooks: {
      ...settings.hooks,
      PostToolUse: nextPostToolUse,
    },
  };
  await fs.writeFile(settingsPath, JSON.stringify(nextSettings, null, 2));

  return {
    disconnected: true,
    removedHooks,
    message: `Removed ${removedHooks} OpenPeach PostToolUse hook${removedHooks === 1 ? '' : 's'} from ${settingsPath}.`,
  };
}

export const disconnectCommand = new Command('disconnect')
  .description('Disconnect OpenPeach hooks from the current Claude Code project')
  .option('--json', 'Print machine-readable JSON')
  .action(async (options: { json?: boolean }) => {
    const result = await disconnectProject();
    if (options.json) {
      console.log(JSON.stringify(result, null, 2));
      return;
    }
    const g = gumEnabled();
    if (result.disconnected) {
      console.log(g ? gumStyle(`${icons.success} ${result.message}`, palette.success, { bold: true }) : brand.success(result.message));
      console.log(g ? gumStyle(`  Matcher: ${OPENPEACH_MATCHER}`, palette.muted) : brand.indent(`Matcher: ${OPENPEACH_MATCHER}`));
      console.log(g ? gumStyle(`  Command: ${OPENPEACH_COMMAND}`, palette.muted) : brand.indent(`Command: ${OPENPEACH_COMMAND}`));
    } else {
      console.log(g ? gumStyle(`${icons.warning} ${result.message}`, palette.warning) : brand.warning(result.message));
    }
  });
