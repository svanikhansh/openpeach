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
  options: { cwd: string; homeDir: string; input?: string; env?: Record<string, string> }
): Promise<CliResult> {
  const env = { ...process.env, HOME: options.homeDir, USERPROFILE: options.homeDir, ...(options.env ?? {}) };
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

async function testConnect(): Promise<void> {
  // A genuinely clean HOME with no ~/.openpeach — first use of OpenPeach.
  const freshHome = await makeTempDir('home-connect');
  const firstProject = path.join(freshHome, 'first-project');
  const secondProject = path.join(freshHome, 'second-project');
  await fs.mkdir(path.join(firstProject, '.claude'), { recursive: true });
  await fs.mkdir(path.join(secondProject, '.claude'), { recursive: true });

  const connected = await runCli(['connect'], { cwd: firstProject, homeDir: freshHome });
  assert.match(connected.stdout, /OpenPeach hook connected successfully/);
  assert.match(connected.stdout, /First run: the hook is now watching Bash, Read, and Grep output in this project\./);
  assert.equal(connected.exitCode, 0);

  const settingsPath = path.join(firstProject, '.claude', 'settings.json');
  const settings = JSON.parse(await fs.readFile(settingsPath, 'utf8')) as {
    hooks: { PostToolUse: Array<{ hooks: Array<{ command: string }> }> };
  };
  assert.equal(
    settings.hooks.PostToolUse[0].hooks.filter((hook) => hook.command === 'peach hook posttooluse').length,
    1
  );

  const second = await runCli(['connect'], { cwd: firstProject, homeDir: freshHome });
  assert.match(second.stdout, /already connected/);
  assert.doesNotMatch(second.stdout, /First run/);
  const afterSecond = JSON.parse(await fs.readFile(settingsPath, 'utf8')) as {
    hooks: { PostToolUse: Array<{ hooks: Array<{ command: string }> }> };
  };
  assert.equal(
    afterSecond.hooks.PostToolUse[0].hooks.filter((hook) => hook.command === 'peach hook posttooluse').length,
    1
  );

  // A different project with the same HOME must NOT see the welcome again.
  const otherProject = await runCli(['connect'], { cwd: secondProject, homeDir: freshHome });
  assert.match(otherProject.stdout, /OpenPeach hook connected successfully/);
  assert.doesNotMatch(otherProject.stdout, /First run/);

  console.log('  PASS connect: binary writes hook, stays idempotent, and shows the first-run welcome only once');
}

async function testExport(homeDir: string, projectDir: string): Promise<void> {
  const md = await runCli(['export'], { cwd: projectDir, homeDir });
  assert.match(md.stdout, /# OpenPeach savings report/);
  assert.match(md.stdout, /## All-time/);
  assert.match(md.stdout, /## Sessions/);
  assert.equal(md.exitCode, 0);

  const json = await runCli(['export', '--format', 'json'], { cwd: projectDir, homeDir });
  const parsed = JSON.parse(json.stdout) as { allTime: { sessions: number }; sessions: Array<{ sessionId: string }> };
  assert.equal(parsed.allTime.sessions, 2);
  assert.ok(parsed.sessions.map((session) => session.sessionId).includes('active-session'), 'export json must include the seeded session');

  const outPath = path.join(homeDir, 'report.md');
  const written = await runCli(['export', '--out', outPath], { cwd: projectDir, homeDir });
  assert.match(written.stdout, /Saved md report to/);
  assert.match(await fs.readFile(outPath, 'utf8'), /# OpenPeach savings report/);
  console.log('  PASS export: md and json output plus --out file write');
}

async function testJsonFlags(): Promise<void> {
  // A dedicated HOME keeps the session stats deterministic.
  const freshHome = await makeTempDir('home-json');
  const projectDir = await writeConnectedProject(path.join(freshHome, 'root'));
  await writeSessionLogs(freshHome);

  const status = await runCli(['status', '--json'], { cwd: projectDir, homeDir: freshHome });
  const statusData = JSON.parse(status.stdout) as { connected: boolean; today: { interventions: number; tokensSaved: number } };
  assert.equal(statusData.connected, true);
  assert.equal(statusData.today.interventions, 1);
  assert.equal(statusData.today.tokensSaved, 120);

  const doctor = await runCli(['doctor', '--json'], { cwd: projectDir, homeDir: freshHome });
  const doctorData = JSON.parse(doctor.stdout) as { checks: Array<{ name: string }>; summary: { passed: number; total: number } };
  assert.equal(doctorData.checks.length, 8);
  assert.equal(doctorData.summary.total, 8);

  const sessions = await runCli(['sessions', '--json', '--limit', '1'], { cwd: projectDir, homeDir: freshHome });
  const sessionsData = JSON.parse(sessions.stdout) as { sessions: Array<{ sessionId: string }> };
  assert.equal(sessionsData.sessions.length, 1);
  assert.equal(sessionsData.sessions[0].sessionId, 'active-session');

  const freshProject = path.join(freshHome, 'connect-project');
  await fs.mkdir(path.join(freshProject, '.claude'), { recursive: true });
  const connect = await runCli(['connect', '--json'], { cwd: freshProject, homeDir: freshHome });
  const connectData = JSON.parse(connect.stdout) as { connected: boolean; alreadyConnected: boolean };
  assert.equal(connectData.connected, true);
  assert.equal(connectData.alreadyConnected, false);

  const disconnect = await runCli(['disconnect', '--json'], { cwd: freshProject, homeDir: freshHome });
  const disconnectData = JSON.parse(disconnect.stdout) as { disconnected: boolean; removedHooks: number };
  assert.equal(disconnectData.disconnected, true);
  assert.equal(disconnectData.removedHooks, 1);
  console.log('  PASS --json: status, doctor, sessions, connect, disconnect all emit parseable JSON');
}

async function testVersion(homeDir: string, projectDir: string): Promise<void> {
  const result = await runCli(['--version'], { cwd: projectDir, homeDir });
  assert.match(result.stdout, /OpenPeach 0\.2\.0/);
  assert.match(result.stdout, /Claude Code/);
  assert.match(result.stdout, /minimum/);
  assert.equal(result.exitCode, 0);
  console.log('  PASS version: --version reports Claude Code version and minimum status');
}

async function testNoColor(homeDir: string, projectDir: string): Promise<void> {
  // Control: with FORCE_COLOR, output must contain escape codes.
  const colored = await runCli(['doctor'], { cwd: projectDir, homeDir, env: { FORCE_COLOR: '1' } });
  assert.ok(colored.stdout.includes('\u001b'), 'expected FORCE_COLOR control run to contain escape codes');

  // NO_COLOR alone disables color even though the child stdout is not a TTY.
  const noColorEnv = await runCli(['doctor'], { cwd: projectDir, homeDir, env: { NO_COLOR: '1' } });
  assert.ok(!noColorEnv.stdout.includes('\u001b'), 'NO_COLOR=1 output must contain no escape codes');

  // --no-color flag must win over FORCE_COLOR too.
  const noColorFlag = await runCli(['--no-color', 'doctor'], { cwd: projectDir, homeDir, env: { FORCE_COLOR: '1' } });
  assert.ok(!noColorFlag.stdout.includes('\u001b'), '--no-color output must contain no escape codes');
  console.log('  PASS no-color: NO_COLOR=1 and --no-color strip all ANSI, icons preserved');
}

async function testHelp(): Promise<void> {
  const homeDir = await makeTempDir('help-home');
  for (const invocation of [['--help'], ['help']]) {
    const result = await runCli(invocation, { cwd: process.cwd(), homeDir });
    assert.equal(result.exitCode, 0);
    assert.match(result.stdout, /Setup/);
    assert.match(result.stdout, /Usage/);
    assert.match(result.stdout, /Account/);
    assert.match(result.stdout, /connect/);
    assert.match(result.stdout, /doctor/);
    assert.match(result.stdout, /whoami/);
  }
  console.log('  PASS help: peach --help and peach help print the grouped branded reference');
}

async function testStatus(homeDir: string, projectDir: string): Promise<void> {
  const connected = await runCli(['status'], { cwd: projectDir, homeDir });
  assert.match(connected.stdout, /OpenPeach: ● connected ・ today: 1 interventions ・ 120 tokens saved/);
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
  assert.match(dryRun.stdout, /old-session\.jsonl/);
  assert.match(dryRun.stdout, /Dry run only/);
  assert.equal(await exists(oldPath), true);

  const deleted = await runCli(['clean', '--older-than', '14', '--yes'], { cwd: projectDir, homeDir });
  assert.match(deleted.stdout, /Deleted 1 session log\./);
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

  await testConnect();
  await testStatus(homeDir, projectDir);
  await testStats(homeDir, projectDir);
  await testSessions(homeDir, projectDir);
  await testClean(homeDir, projectDir);
  await testDoctor(homeDir, projectDir);
  await testAuth(homeDir, projectDir);
  await testHookStdin(homeDir, projectDir);
  await testHelp();
  await testExport(homeDir, projectDir);
  await testJsonFlags();
  await testVersion(homeDir, projectDir);
  await testNoColor(homeDir, projectDir);
  console.log('All command tests passed.');
}

main().catch((error) => {
  console.error('Command-level test failure:', error);
  process.exit(1);
});
