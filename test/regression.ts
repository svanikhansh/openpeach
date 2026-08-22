#!/usr/bin/env node
import assert from 'assert/strict';
import { promises as fs } from 'fs';
import os from 'os';
import path from 'path';
import { fileURLToPath } from 'url';
import { connectProject } from '../src/commands/connect.js';
import { disconnectProject } from '../src/commands/disconnect.js';
import { collectChecks } from '../src/commands/doctor.js';
import {
  createLocalCredentials,
  getCredentialsPath,
  readLocalCredentials,
  removeLocalCredentials,
} from '../src/lib/credentials.js';
import { aggregateSessionStatsFromDirectory } from '../src/lib/session-stats.js';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const projectRoot = path.resolve(__dirname, '..');

async function makeTempDirectory(prefix: string): Promise<string> {
  return fs.mkdtemp(path.join(os.tmpdir(), `openpeach-${prefix}-`));
}

async function testConnect() {
  const emptyProject = await makeTempDirectory('connect-empty');
  await fs.mkdir(path.join(emptyProject, '.claude'));

  const first = await connectProject(emptyProject);
  assert.equal(first.connected, true);
  assert.equal(first.alreadyConnected, false);
  const emptySettings = JSON.parse(await fs.readFile(path.join(emptyProject, '.claude/settings.json'), 'utf8'));
  assert.deepEqual(emptySettings, {
    hooks: {
      PostToolUse: [{
        matcher: 'Bash|Read|Grep',
        hooks: [{ type: 'command', command: 'peach hook posttooluse' }],
      }],
    },
  });

  const mergedProject = await makeTempDirectory('connect-merge');
  await fs.mkdir(path.join(mergedProject, '.claude'));
  const settingsPath = path.join(mergedProject, '.claude/settings.json');
  const originalSettings = {
    permissions: { allow: ['Bash(git status)'] },
    hooks: {
      PreToolUse: [{ matcher: 'Bash', hooks: [{ type: 'command', command: 'other pre-hook' }] }],
      PostToolUse: [{ matcher: 'Bash|Read|Grep', hooks: [{ type: 'command', command: 'other post-hook' }] }],
    },
  };
  await fs.writeFile(settingsPath, JSON.stringify(originalSettings, null, 2));

  const merged = await connectProject(mergedProject);
  assert.equal(merged.alreadyConnected, false);
  const mergedSettings = JSON.parse(await fs.readFile(settingsPath, 'utf8'));
  assert.deepEqual(mergedSettings.permissions, originalSettings.permissions);
  assert.deepEqual(mergedSettings.hooks.PreToolUse, originalSettings.hooks.PreToolUse);
  assert.equal(mergedSettings.hooks.PostToolUse[0].hooks.length, 2);

  const second = await connectProject(mergedProject);
  assert.equal(second.alreadyConnected, true);
  const idempotentSettings = JSON.parse(await fs.readFile(settingsPath, 'utf8'));
  assert.equal(idempotentSettings.hooks.PostToolUse[0].hooks.filter((hook: { command: string }) => hook.command === 'peach hook posttooluse').length, 1);

  console.log('  PASS connect: empty settings, merge preservation, idempotency');
}

async function testDisconnect() {
  const project = await makeTempDirectory('disconnect');
  const claudeDir = path.join(project, '.claude');
  await fs.mkdir(claudeDir);
  const settingsPath = path.join(claudeDir, 'settings.json');
  await fs.writeFile(settingsPath, JSON.stringify({
    permissions: { allow: ['Bash(git status)'] },
    hooks: {
      PreToolUse: [{ matcher: 'Bash', hooks: [{ type: 'command', command: 'other pre-hook' }] }],
      PostToolUse: [{
        matcher: 'Bash|Read|Grep',
        hooks: [
          { type: 'command', command: 'peach hook posttooluse' },
          { type: 'command', command: 'other post-hook' },
        ],
      }],
    },
  }, null, 2));

  const result = await disconnectProject(project);
  assert.equal(result.removedHooks, 1);
  const settings = JSON.parse(await fs.readFile(settingsPath, 'utf8'));
  assert.deepEqual(settings.permissions, { allow: ['Bash(git status)'] });
  assert.deepEqual(settings.hooks.PreToolUse, [{ matcher: 'Bash', hooks: [{ type: 'command', command: 'other pre-hook' }] }]);
  assert.deepEqual(settings.hooks.PostToolUse, [{
    matcher: 'Bash|Read|Grep',
    hooks: [{ type: 'command', command: 'other post-hook' }],
  }]);
  const absent = await disconnectProject(project);
  assert.equal(absent.removedHooks, 0);

  console.log('  PASS disconnect: removes only OpenPeach hook and reports absence');
}

function makeDoctorDependencies(overrides: Partial<Parameters<typeof collectChecks>[0]> = {}) {
  const settings = JSON.stringify({
    hooks: {
      PostToolUse: [{ matcher: 'Bash|Read|Grep', hooks: [{ type: 'command', command: 'peach hook posttooluse' }] }],
    },
  });
  return {
    nodeVersion: '22.0.0',
    cwd: '/project',
    homeDir: '/home/tester',
    resolveCommand: (command: string) => command === 'claude' ? '/usr/local/bin/claude' : `/usr/local/bin/${command}`,
    runVersionCommand: () => '2.1.130',
    stat: async () => ({ isDirectory: () => true }),
    readFile: async () => settings,
    checkWritable: async () => true,
    ...overrides,
  };
}

async function testDoctor() {
  const baseline = await collectChecks(makeDoctorDependencies());
  assert.equal(baseline.length, 8);
  assert.equal(baseline.every((check) => check.passed), true);

  const failures: Array<[string, Partial<Parameters<typeof collectChecks>[0]>]> = [
    ['Node.js >= 18', { nodeVersion: '17.9.0' }],
    ['Claude Code resolves and --version succeeds', { claudeResolvedOverride: false }],
    ['Claude Code >= 2.1.121', { claudeVersionPassedOverride: false }],
    ['Current directory has .claude/', { stat: async () => { throw new Error('missing'); } }],
    ['.claude/settings.json is valid JSON', { readFile: async () => '{invalid', hookPassedOverride: true }],
    ['OpenPeach PostToolUse hook is configured', { hookPassedOverride: false }],
    ['peach and openpeach resolve on PATH', { resolveCommand: (command: string) => command === 'peach' ? null : command === 'claude' ? '/usr/local/bin/claude' : `/usr/local/bin/${command}` }],
    ['~/.openpeach/ is writable', { checkWritable: async () => false }],
  ];

  for (const [name, override] of failures) {
    const checks = await collectChecks(makeDoctorDependencies(override));
    const failed = checks.find((check) => check.name === name);
    assert.ok(failed, `missing doctor check: ${name}`);
    assert.equal(failed.passed, false, `expected ${name} to fail independently`);
    assert.equal(checks.filter((check) => !check.passed).length, 1, `expected only ${name} to fail`);
  }

  console.log('  PASS doctor: 8 checks pass and fail independently with injected dependencies');
}

async function testCredentials() {
  const homeDir = await makeTempDirectory('credentials');
  assert.equal(await readLocalCredentials(homeDir), null);
  assert.equal(await removeLocalCredentials(homeDir), false);

  const credentials = await createLocalCredentials(homeDir);
  assert.equal(credentials.tier, 'free');
  assert.equal(credentials.token.length, 64);
  assert.equal((await readLocalCredentials(homeDir))?.token, credentials.token);
  assert.equal((await fs.stat(getCredentialsPath(homeDir))).isFile(), true);
  assert.equal(await removeLocalCredentials(homeDir), true);
  assert.equal(await readLocalCredentials(homeDir), null);

  console.log('  PASS credentials: create, read, logout, and not-logged-in behavior');
}

async function testSessionStats() {
  const fixtureDir = path.join(__dirname, 'fixtures/session-logs');
  const tempFixtureDir = await makeTempDirectory('session-stats');
  for (const fileName of ['current-session.jsonl', 'prior-session.jsonl']) {
    await fs.copyFile(path.join(fixtureDir, fileName), path.join(tempFixtureDir, fileName));
  }
  const now = Date.parse('2026-08-22T12:00:00.000Z');
  await fs.utimes(path.join(tempFixtureDir, 'current-session.jsonl'), new Date(now), new Date(now));
  await fs.utimes(path.join(tempFixtureDir, 'prior-session.jsonl'), new Date(now - 12 * 24 * 60 * 60 * 1000), new Date(now - 12 * 24 * 60 * 60 * 1000));
  const report = await aggregateSessionStatsFromDirectory(tempFixtureDir, now);

  assert.equal(report.allTime.sessions, 2);
  assert.equal(report.allTime.interventions, 3);
  assert.equal(report.allTime.tokensSaved, 230);
  assert.equal(report.allTime.averageTokensSavedPerIntervention, 76.67);
  assert.equal(report.today.interventions, 1);
  assert.equal(report.today.tokensSaved, 120);
  assert.equal(report.last7Days.interventions, 2);
  assert.equal(report.last7Days.tokensSaved, 150);
  assert.equal(report.prior7Days.interventions, 1);
  assert.equal(report.prior7Days.tokensSaved, 80);
  assert.equal(report.byTool.Bash.allTime.tokensSaved, 120);
  assert.equal(report.byTool.Read.last7Days.tokensSaved, 30);
  assert.equal(report.byTool.Grep.last7Days.tokensSaved, 0);
  assert.deepEqual(report.sessions.map((session) => session.sessionId), ['current-session', 'prior-session']);

  console.log('  PASS session-stats: fixture aggregation math, periods, tools, and ordering');
}

async function testBuildIntegrity() {
  const packageJson = JSON.parse(await fs.readFile(path.join(projectRoot, 'package.json'), 'utf8')) as {
    bin?: Record<string, string>;
  };
  assert.equal((await fs.readFile(path.join(projectRoot, 'dist/cli.js'), 'utf8')).startsWith('#!/usr/bin/env node'), true);
  assert.equal(packageJson.bin?.peach, 'dist/cli.js');
  assert.equal(packageJson.bin?.openpeach, 'bin/openpeach');
  // The openpeach launcher must also be a shebang script.
  assert.equal((await fs.readFile(path.join(projectRoot, 'bin/openpeach'), 'utf8')).startsWith('#!/usr/bin/env node'), true);
  for (const target of [packageJson.bin?.peach, packageJson.bin?.openpeach]) {
    assert.ok(target);
    assert.equal((await fs.stat(path.join(projectRoot, target))).isFile(), true);
  }

  console.log('  PASS build-integrity: CLI shebang and both bin targets exist');
}

async function main() {
  console.log('OpenPeach regression tests');
  await testConnect();
  await testDisconnect();
  await testDoctor();
  await testCredentials();
  await testSessionStats();
  await testBuildIntegrity();
  console.log('All regression suites passed.');
}

main().catch((error) => {
  console.error('Regression test failure:', error);
  process.exit(1);
});
