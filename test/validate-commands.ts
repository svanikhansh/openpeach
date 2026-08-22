#!/usr/bin/env node
import assert from 'assert/strict';
import { execFile, spawn } from 'child_process';
import { promises as fs } from 'fs';
import os from 'os';
import path from 'path';
import { promisify } from 'util';
import { fileURLToPath } from 'url';

const execFileAsync = promisify(execFile);
const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const projectRoot = path.resolve(__dirname, '..');
const CLI = path.join(projectRoot, 'dist', 'cli.js');

interface CliResult {
  stdout: string;
  stderr: string;
  exitCode: number;
}

async function runCli(
  args: string[],
  options: { cwd: string; homeDir: string; input?: string }
): Promise<CliResult> {
  const env = { ...process.env, HOME: options.homeDir, USERPROFILE: options.homeDir };
  try {
    const result = await execFileAsync(process.execPath, [CLI, ...args], {
      cwd: options.cwd,
      env,
      encoding: 'utf8',
    });
    return { stdout: result.stdout, stderr: result.stderr, exitCode: 0 };
  } catch (error) {
    const failed = error as { code?: number; stdout?: string; stderr?: string };
    return { stdout: failed.stdout ?? '', stderr: failed.stderr ?? '', exitCode: failed.code ?? 1 };
  }
}

// execFile does not pipe stdin on this Node version, so hook commands that
// read a payload from stdin go through spawn with an explicit write + end.
function runCliWithInput(
  args: string[],
  options: { cwd: string; homeDir: string; input: string }
): Promise<CliResult> {
  return new Promise((resolve) => {
    const child = spawn(process.execPath, [CLI, ...args], {
      cwd: options.cwd,
      env: { ...process.env, HOME: options.homeDir, USERPROFILE: options.homeDir },
    });
    let stdout = '';
    let stderr = '';
    child.stdout.on('data', (chunk: Buffer) => { stdout += chunk.toString('utf8'); });
    child.stderr.on('data', (chunk: Buffer) => { stderr += chunk.toString('utf8'); });
    child.on('close', (code) => resolve({ stdout, stderr, exitCode: code ?? 1 }));
    child.stdin.end(options.input);
  });
}

async function makeTempDir(prefix: string): Promise<string> {
  return fs.mkdtemp(path.join(os.tmpdir(), `openpeach-cmd-${prefix}-`));
}

async function exists(filePath: string): Promise<boolean> {
  try {
    return (await fs.stat(filePath)).isFile();
  } catch {
    return false;
  }
}

async function writeConnectedProject(root: string): Promise<string> {
  const projectDir = path.join(root, 'project');
  await fs.mkdir(path.join(projectDir, '.claude'), { recursive: true });
  await fs.writeFile(
    path.join(projectDir, '.claude', 'settings.json'),
    JSON.stringify({
      hooks: {
        PostToolUse: [
          { matcher: 'Bash|Read|Grep', hooks: [{ type: 'command', command: 'peach hook posttooluse' }] },
        ],
      },
    }, null, 2)
  );
  return projectDir;
}

async function writeSessionLogs(homeDir: string): Promise<void> {
  const sessionDir = path.join(homeDir, '.openpeach', 'sessions');
  await fs.mkdir(sessionDir, { recursive: true });
  const now = Date.now();
  const daysAgo = (days: number) => new Date(now - days * 24 * 60 * 60 * 1000);

  const freshEntry = JSON.stringify({
    timestamp: new Date(now).toISOString(),
    tool_name: 'Bash',
    original_chars: 4000,
    truncated_chars: 1500,
    tokens_saved_estimate: 120,
    tier: 'free',
  });
  const freshPath = path.join(sessionDir, 'active-session.jsonl');
  await fs.writeFile(freshPath, freshEntry + '\n');
  await fs.utimes(freshPath, new Date(now), new Date(now));

  const oldEntry = JSON.stringify({
    timestamp: daysAgo(20).toISOString(),
    tool_name: 'Read',
    original_chars: 3000,
    truncated_chars: 1000,
    tokens_saved_estimate: 80,
    tier: 'free',
  });
  const oldPath = path.join(sessionDir, 'old-session.jsonl');
  await fs.writeFile(oldPath, oldEntry + '\n');
  await fs.utimes(oldPath, daysAgo(20), daysAgo(20));
}

async function testConnect(homeDir: string, projectDir: string): Promise<void> {
  const freshProject = path.join(homeDir, 'fresh-project');
  await fs.mkdir(path.join(freshProject, '.claude'), { recursive: true });

  const connected = await runCli(['connect'], { cwd: freshProject, homeDir });
  assert.match(connected.stdout, /OpenPeach hook connected successfully/);
  assert.equal(connected.exitCode, 0);

  const settingsPath = path.join(freshProject, '.claude', 'settings.json');
  const settings = JSON.parse(await fs.readFile(settingsPath, 'utf8')) as {
    hooks: { PostToolUse: Array<{ hooks: Array<{ command: string }> }> };
  };
  assert.equal(
    settings.hooks.PostToolUse[0].hooks.filter((hook) => hook.command === 'peach hook posttooluse').length,
    1
  );

  const second = await runCli(['connect'], { cwd: freshProject, homeDir });
  assert.match(second.stdout, /already connected/);
  const afterSecond = JSON.parse(await fs.readFile(settingsPath, 'utf8')) as {
    hooks: { PostToolUse: Array<{ hooks: Array<{ command: string }> }> };
  };
  assert.equal(
    afterSecond.hooks.PostToolUse[0].hooks.filter((hook) => hook.command === 'peach hook posttooluse').length,
    1
  );
  console.log('  PASS connect: binary writes hook and stays idempotent across runs');
}

async function testStatus(homeDir: string, projectDir: string): Promise<void> {
  const connected = await runCli(['status'], { cwd: projectDir, homeDir });
  assert.match(connected.stdout, /OpenPeach: connected · today: 1 interventions · 120 tokens saved/);
  assert.equal(connected.exitCode, 0);
  console.log("  PASS status: binary prints connected project and today's savings");
}

async function testStats(homeDir: string, projectDir: string): Promise<void> {
  const table = await runCli(['stats'], { cwd: projectDir, homeDir });
  assert.match(table.stdout, /OpenPeach Session Statistics/);
  assert.match(table.stdout, /Interventions/);
  assert.equal(table.exitCode, 0);

  const json = await runCli(['stats', '--json'], { cwd: projectDir, homeDir });
  const report = JSON.parse(json.stdout) as {
    allTime: { sessions: number; interventions: number; tokensSaved: number };
    byTool: Record<string, { allTime: { interventions: number; tokensSaved: number } }>;
  };
  assert.equal(report.allTime.sessions, 2);
  assert.equal(report.allTime.interventions, 2);
  assert.equal(report.allTime.tokensSaved, 200);
  assert.equal(report.byTool.Bash.allTime.tokensSaved, 120);
  console.log('  PASS stats: table and --json output match seeded session logs');
}

async function testSessions(homeDir: string, projectDir: string): Promise<void> {
  const limited = await runCli(['sessions', '--limit', '1'], { cwd: projectDir, homeDir });
  assert.match(limited.stdout, /Session ID/);
  assert.match(limited.stdout, /active-sessi\.\.\./);
  assert.doesNotMatch(limited.stdout, /old-session/);
  assert.equal(limited.exitCode, 0);
  console.log('  PASS sessions: binary lists newest sessions and honors --limit');
}

async function testClean(homeDir: string, projectDir: string): Promise<void> {
  const oldPath = path.join(homeDir, '.openpeach', 'sessions', 'old-session.jsonl');
  const freshPath = path.join(homeDir, '.openpeach', 'sessions', 'active-session.jsonl');

  const dryRun = await runCli(['clean', '--older-than', '14'], { cwd: projectDir, homeDir });
  assert.match(dryRun.stdout, /WOULD DELETE old-session\.jsonl/);
  assert.match(dryRun.stdout, /Dry run only/);
  assert.equal(await exists(oldPath), true);

  const deleted = await runCli(['clean', '--older-than', '14', '--yes'], { cwd: projectDir, homeDir });
  assert.match(deleted.stdout, /Deleted 1 session/);
  assert.equal(await exists(oldPath), false);
  assert.equal(await exists(freshPath), true);
  assert.equal(deleted.exitCode, 0);
  console.log('  PASS clean: dry-run lists candidates, --yes actually deletes only old logs');
}

async function testDoctor(homeDir: string, projectDir: string): Promise<void> {
  const result = await runCli(['doctor'], { cwd: projectDir, homeDir });
  assert.match(result.stdout, /Node\.js >= 18/);
  assert.match(result.stdout, /\.claude\/settings\.json is valid JSON/);
  assert.match(result.stdout, /OpenPeach PostToolUse hook is configured/);
  assert.match(result.stdout, /~\/\.openpeach\/ is writable/);
  assert.match(result.stdout, /(All checks passed — ready to use\.|\d+\/8 checks passed)/);
  console.log(`  PASS doctor: binary ran all checks (summary: ${result.stdout.trim().split('\\n').pop()})`);
}

async function testAuth(homeDir: string, projectDir: string): Promise<void> {
  const login = await runCli(['login'], { cwd: projectDir, homeDir });
  assert.match(login.stdout, /Local-only placeholder credentials created\./);
  const credentialsPath = path.join(homeDir, '.openpeach', 'credentials.json');
  const credentials = JSON.parse(await fs.readFile(credentialsPath, 'utf8')) as { token: string; tier: string };
  assert.equal(credentials.token.length, 64);
  assert.equal(credentials.tier, 'free');

  const whoami = await runCli(['whoami'], { cwd: projectDir, homeDir });
  assert.match(whoami.stdout, /Tier: free/);

  const logout = await runCli(['logout'], { cwd: projectDir, homeDir });
  assert.match(logout.stdout, /Local credentials removed\./);
  assert.equal(await exists(credentialsPath), false);

  const loggedOut = await runCli(['whoami'], { cwd: projectDir, homeDir });
  assert.match(loggedOut.stdout, /Not logged in/);
  console.log('  PASS auth: login writes credentials, whoami reads them, logout removes them');
}

async function testHookStdin(homeDir: string, projectDir: string): Promise<void> {
  const fixturePath = path.join(__dirname, 'fixtures', 'pytest-output.json');
  const payload = await fs.readFile(fixturePath, 'utf8');
  const originalLength = JSON.parse(payload).tool_response.output.length;

  const hooked = await runCliWithInput(['hook', 'posttooluse'], { cwd: projectDir, homeDir, input: payload });
  assert.equal(hooked.exitCode, 0);
  const output = JSON.parse(hooked.stdout) as {
    hookSpecificOutput: { hookEventName: string; updatedToolOutput: string };
  };
  assert.equal(output.hookSpecificOutput.hookEventName, 'PostToolUse');
  assert.ok(output.hookSpecificOutput.updatedToolOutput.length < originalLength);
  assert.match(output.hookSpecificOutput.updatedToolOutput, /test_checkout_flow/);

  const logPath = path.join(homeDir, '.openpeach', 'sessions', 'test-session-007.jsonl');
  const logLine = (await fs.readFile(logPath, 'utf8')).trim().split('\n').pop() as string;
  const entry = JSON.parse(logLine) as {
    tool_name: string;
    original_chars: number;
    tokens_saved_estimate: number;
    tier: string;
  };
  assert.equal(entry.tool_name, 'Bash');
  assert.equal(entry.original_chars, originalLength);
  assert.ok(entry.tokens_saved_estimate > 0);
  assert.equal(entry.tier, 'free');

  const short = await runCliWithInput(['hook', 'posttooluse'], {
    cwd: projectDir,
    homeDir,
    input: JSON.stringify({ session_id: 'short', tool_name: 'Bash', tool_response: { output: 'hi' }, cwd: '/x' }),
  });
  assert.equal(short.stdout.trim(), '');
  assert.equal(await exists(path.join(homeDir, '.openpeach', 'sessions', 'short.jsonl')), false);

  const invalid = await runCliWithInput(['hook', 'posttooluse'], { cwd: projectDir, homeDir, input: 'not json' });
  assert.equal(invalid.stdout.trim(), '');
  console.log('  PASS hook posttooluse: parses stdin payload, truncates, logs, and emits updatedToolOutput');
}

async function main() {
  console.log('OpenPeach command-level tests');
  const root = await makeTempDir('all');
  const homeDir = await makeTempDir('home');
  const projectDir = await writeConnectedProject(root);
  await writeSessionLogs(homeDir);

  await testConnect(homeDir, projectDir);
  await testStatus(homeDir, projectDir);
  await testStats(homeDir, projectDir);
  await testSessions(homeDir, projectDir);
  await testClean(homeDir, projectDir);
  await testDoctor(homeDir, projectDir);
  await testAuth(homeDir, projectDir);
  await testHookStdin(homeDir, projectDir);
  console.log('All command tests passed.');
}

main().catch((error) => {
  console.error('Command-level test failure:', error);
  process.exit(1);
});
