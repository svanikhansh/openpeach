import { Command } from 'commander';
import { promises as fs } from 'fs';
import path from 'path';
import { icons, palette } from '../brand.js';
import { aggregateSessionStats } from '../lib/session-stats.js';
import { gumStyle } from '../lib/gum.js';
import { OPENPEACH_COMMAND, OPENPEACH_MATCHER, SettingsFile } from './connect.js';

export async function isProjectConnected(cwd = process.cwd()): Promise<boolean> {
  try {
    const settings = JSON.parse(
      await fs.readFile(path.join(cwd, '.claude', 'settings.json'), 'utf8')
    ) as SettingsFile;
    return (settings.hooks?.PostToolUse ?? []).some(
      (entry) => entry.matcher === OPENPEACH_MATCHER &&
        entry.hooks.some((hook) => hook.type === 'command' && hook.command === OPENPEACH_COMMAND)
    );
  } catch {
    return false;
  }
}

export interface StatusData {
  connected: boolean;
  today: {
    interventions: number;
    tokensSaved: number;
  };
}

export async function getStatusData(cwd = process.cwd(), now = Date.now()): Promise<StatusData> {
  const [connected, report] = await Promise.all([
    isProjectConnected(cwd),
    aggregateSessionStats(now),
  ]);
  return {
    connected,
    today: {
      interventions: report.today.interventions,
      tokensSaved: report.today.tokensSaved,
    },
  };
}

export async function getStatusLine(cwd = process.cwd(), now = Date.now()): Promise<string> {
  const { connected, today } = await getStatusData(cwd, now);
  const dot = connected ? icons.connected : icons.disconnected;
  return `OpenPeach: ${dot} ${connected ? 'connected' : 'not connected'} ${icons.bullet} today: ${today.interventions} interventions ${icons.bullet} ${today.tokensSaved} tokens saved`;
}

export const statusCommand = new Command('status')
  .description("Show OpenPeach's compact connection and today's savings status")
  .option('--json', 'Print machine-readable JSON')
  .action(async (options: { json?: boolean }) => {
    if (options.json) {
      console.log(JSON.stringify(await getStatusData(), null, 2));
      return;
    }
    console.log(gumStyle(await getStatusLine(), palette.accent, { bold: true }));
  });
