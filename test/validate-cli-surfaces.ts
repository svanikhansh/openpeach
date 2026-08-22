#!/usr/bin/env node
import assert from 'assert/strict';
import { execFile } from 'child_process';
import { promises as fs } from 'fs';
import os from 'os';
import path from 'path';
import { promisify } from 'util';
import { disconnectProject } from '../src/commands/disconnect.js';
import { findCleanCandidates } from '../src/commands/clean.js';
import { aggregateSessionStatsFromDirectory } from '../src/lib/session-stats.js';

const execFileAsync = promisify(execFile);

async function main() {
  const root = await fs.mkdtemp(path.join(os.tmpdir(), 'openpeach-cli-'));
  const projectDir = path.join(root, 'project');
  const settingsDir = path.join(projectDir, '.claude');
  const sessionDir = path.join(root, 'sessions');
  await fs.mkdir(settingsDir, { recursive: true });
  await fs.mkdir(sessionDir, { recursive: true });

  await fs.writeFile(path.join(settingsDir, 'settings.json'), JSON.stringify({
    permissions: { allow: ['Bash(git status)'] },
    hooks: {
      PreToolUse: [{ matcher: 'Bash', hooks: [{ type: 'command', command: 'other pre-hook' }] }],
      PostToolUse: [
        {
          matcher: 'Bash|Read|Grep',
          hooks: [
            { type: 'command', command: 'peach hook posttooluse' },
            { type: 'command', command: 'other post-hook' },
          ],
        },
      ],
    },
  }, null, 2));

  const { stdout: disconnectOutput } = await execFileAsync(
    process.execPath,
    [path.resolve('dist/cli.js'), 'disconnect'],
    { cwd: projectDir }
  );
  assert.match(disconnectOutput, /Removed 1 OpenPeach PostToolUse hook/);

  const afterDisconnect = JSON.parse(await fs.readFile(path.join(settingsDir, 'settings.json'), 'utf8')) as Record<string, any>;
  assert.deepEqual(afterDisconnect.permissions, { allow: ['Bash(git status)'] });
  assert.deepEqual(afterDisconnect.hooks.PreToolUse, [{ matcher: 'Bash', hooks: [{ type: 'command', command: 'other pre-hook' }] }]);
  assert.deepEqual(afterDisconnect.hooks.PostToolUse, [{
    matcher: 'Bash|Read|Grep',
    hooks: [{ type: 'command', command: 'other post-hook' }],
  }]);
  const secondDisconnect = await disconnectProject(projectDir);
  assert.equal(secondDisconnect.removedHooks, 0);
  assert.match(secondDisconnect.message, /OpenPeach hook is not connected/);

  const now = Date.parse('2026-08-22T12:00:00.000Z');
  const recentPath = path.join(sessionDir, 'recent-session.jsonl');
  const priorPath = path.join(sessionDir, 'prior-session.jsonl');
  await fs.writeFile(recentPath, `${JSON.stringify({ timestamp: '2026-08-22T10:00:00.000Z', tool_name: 'Bash', tokens_saved_estimate: 120 })}\n`);
  await fs.writeFile(priorPath, `${JSON.stringify({ timestamp: '2026-08-10T10:00:00.000Z', tool_name: 'Read', tokens_saved_estimate: 80 })}\n`);
  await fs.utimes(recentPath, new Date(now), new Date(now));
  await fs.utimes(priorPath, new Date(now - 20 * 24 * 60 * 60 * 1000), new Date(now - 20 * 24 * 60 * 60 * 1000));

  const report = await aggregateSessionStatsFromDirectory(sessionDir, now);
  assert.equal(report.today.tokensSaved, 120);
  assert.equal(report.last7Days.tokensSaved, 120);
  assert.equal(report.prior7Days.tokensSaved, 80);
  assert.equal(report.sessions[0].sessionId, 'recent-session');

  const candidates = await findCleanCandidates(14, now, sessionDir);
  assert.deepEqual(candidates.map((candidate) => candidate.fileName), ['prior-session.jsonl']);
  assert.equal((await fs.stat(priorPath)).isFile(), true);
  await fs.unlink(priorPath);
  assert.equal((await fs.stat(recentPath)).isFile(), true);

  console.log('CLI surface validation passed.');
  console.log(`  peach disconnect output: ${disconnectOutput.trim()}`);
  console.log('  disconnect preserves unrelated settings and is idempotent');
  console.log('  session periods report today/current-week/prior-week totals');
  console.log('  clean identifies old logs without deleting during dry-run');
}

main().catch((error) => {
  console.error('CLI surface validation failed:', error);
  process.exit(1);
});
