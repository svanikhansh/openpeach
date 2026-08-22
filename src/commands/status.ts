import { Command } from 'commander';
import { promises as fs } from 'fs';
import path from 'path';
import { aggregateSessionStats } from '../lib/session-stats.js';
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

export async function getStatusLine(cwd = process.cwd(), now = Date.now()): Promise<string> {
  const [connected, report] = await Promise.all([
    isProjectConnected(cwd),
    aggregateSessionStats(now),
  ]);
  return `OpenPeach: ${connected ? 'connected' : 'not connected'} · today: ${report.today.interventions} interventions · ${report.today.tokensSaved} tokens saved`;
}

export const statusCommand = new Command('status')
  .description("Show OpenPeach's compact connection and today's savings status")
  .action(async () => {
    console.log(await getStatusLine());
  });
