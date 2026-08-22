#!/usr/bin/env node
import assert from 'assert/strict';
import React from 'react';
import { PassThrough } from 'stream';
import { render } from 'ink';
import { App } from '../src/App.js';
import { Banner } from '../src/components/Banner.js';
import { TabBar, TabContent, TabId } from '../src/components/Tabs.js';
import { CommandPalette } from '../src/components/CommandPalette.js';
import { PromptBox } from '../src/components/PromptBox.js';
import { ShortcutBar } from '../src/components/ShortcutBar.js';
import { WorkspaceContextProvider } from '../src/components/WorkspaceContext.js';
import { setColorEnabled } from '../src/brand.js';
import { REVEAL_INTERVAL_MS, REVEAL_STEPS, REVEAL_TOTAL_MS, useStartupReveal } from '../src/hooks/useStartupReveal.js';
import { aggregateSessionStats, aggregateSessionStatsFromDirectory } from '../src/lib/session-stats.js';

function createTerminal(columns: number, ttyStdin = true) {
  const stdout = new PassThrough() as PassThrough & { columns: number; rows: number };
  const stdin = new PassThrough() as PassThrough & {
    isTTY: boolean;
    setRawMode: (enabled: boolean) => PassThrough;
    ref: () => PassThrough;
    unref: () => PassThrough;
  };
  stdout.columns = columns;
  stdout.rows = 40;
  stdin.isTTY = ttyStdin;
  stdin.setRawMode = () => stdin;
  // Ink's App calls stdin.ref() when it activates raw mode; real TTY streams
  // have it, PassThrough streams do not.
  stdin.ref = () => stdin;
  stdin.unref = () => stdin;
  return { stdout, stdin };
}

function stripAnsi(value: string): string {
  return value
    .replace(/[\u001B\u009B][[\]]()#;?]*(?:(?:(?:[a-zA-Z\d]*(?:;[-a-zA-Z\d/#&.:=?%@~_]+)*)?\u0007)|(?:(?:\d{1,4}(?:;\d{0,4})*)?[\dA-PR-TZcf-nq-uy=><~]))/g, '')
    .replace(/\u001b\[[0-?]*[ -/]*[@-~]/g, '')
    .replace(/\r/g, '')
    .replace(/\u001b\].*?(?:\u0007|\u001b\\)/g, '')
    .replace(/\u001b./g, '');
}

function Snapshot({ tab, populated, report, reveal = null }: { tab: TabId; populated: boolean; report: Awaited<ReturnType<typeof aggregateSessionStats>> | null; reveal?: number | null }) {
  return (
    <WorkspaceContextProvider>
      <TabBar active={tab} />
      <TabContent tab={tab} report={populated ? report : null} reveal={reveal} />
      <PromptBox onSubmit={() => {}} />
      <ShortcutBar />
    </WorkspaceContextProvider>
  );
}

async function renderSnapshot(tab: TabId, columns: number, populated: boolean, report: Awaited<ReturnType<typeof aggregateSessionStats>> | null): Promise<string> {
  const terminal = createTerminal(columns);
  const chunks: Buffer[] = [];
  terminal.stdout.on('data', (chunk: Buffer) => chunks.push(chunk));
  const instance = render(<Snapshot tab={tab} populated={populated} report={report} />, {
    stdout: terminal.stdout,
    stdin: terminal.stdin,
    stderr: terminal.stdout,
    patchConsole: false,
    exitOnCtrlC: false,
  });

  await new Promise((resolve) => setTimeout(resolve, 250));
  instance.unmount();
  await new Promise((resolve) => setTimeout(resolve, 50));
  return stripAnsi(Buffer.concat(chunks).toString('utf8'))
    .replace(/[\u001b\u0090\u009b][^\n]*/g, '')
    .split('\n')
    .filter((line) => line.trim().length > 0)
    .join('\n');
}

function AnimatedBanner() {
  const reveal = useStartupReveal();
  return <Banner reveal={reveal} />;
}

// Render the real animated banner and capture the frames Ink emits as the
// startup reveal sweeps. Each non-TTY frame starts with the header marker.
async function captureStartupFrames(): Promise<string[]> {
  const terminal = createTerminal(120);
  const chunks: Buffer[] = [];
  terminal.stdout.on('data', (chunk: Buffer) => chunks.push(chunk));
  const instance = render(<AnimatedBanner />, {
    stdout: terminal.stdout,
    stdin: terminal.stdin,
    stderr: terminal.stdout,
    patchConsole: false,
    exitOnCtrlC: false,
    // debug writes every frame to stdout on each render instead of buffering
    // to lastOutput, which is what CI mode does. Without this, GitHub Actions
    // (CI=true) collapses the startup reveal into a single frame and the
    // animation assertions cannot observe individual frames.
    debug: true,
  });

  await new Promise((resolve) => setTimeout(resolve, REVEAL_TOTAL_MS + 300));
  instance.unmount();
  await new Promise((resolve) => setTimeout(resolve, 50));

  const cumulative = stripAnsi(Buffer.concat(chunks).toString('utf8')).replace(/\r/g, '');
  const marker = '┌  Welcome to OpenPeach';
  const segments = cumulative.split(marker).filter((segment) => segment.trim().length > 0);
  const frames: string[] = [];
  for (const segment of segments) {
    const frame = (marker + segment).split('\n').filter((line) => line.trim().length > 0).join('\n');
    if (frames.length === 0 || frames[frames.length - 1] !== frame) {
      frames.push(frame);
    }
  }
  return frames;
}

async function main() {
  const report = await aggregateSessionStats();

  const overview = await renderSnapshot('overview', 120, true, report);
  const history = await renderSnapshot('history', 120, false, null);
  const help = await renderSnapshot('help', 120, false, null);

  assert.ok(overview.includes('Overview'), 'overview tab label missing');
  assert.ok(overview.includes('History'), 'history tab label missing');
  assert.ok(overview.includes('Help'), 'help tab label missing');
  assert.ok(overview.includes('Welcome to OpenPeach'), 'overview banner missing');
  assert.ok(overview.includes('Savings trend'), 'savings trend missing from overview');
  assert.ok(overview.includes('Ctrl+C'), 'shortcut bar missing from output');

  assert.ok(history.includes('History'), 'history tab content missing');
  assert.ok(history.includes('No sessions recorded yet'), 'empty history message missing from history tab');

  assert.ok(help.includes('Setup'), 'help tab missing Setup section');
  assert.ok(help.includes('Usage'), 'help tab missing Usage section');
  assert.ok(help.includes('Account'), 'help tab missing Account section');
  assert.ok(help.includes('export'), 'help tab missing export command');

  assert.equal(REVEAL_TOTAL_MS, 400, 'startup animation must stay under ~400ms');
  assert.equal(REVEAL_STEPS * REVEAL_INTERVAL_MS, REVEAL_TOTAL_MS);

  // Ctrl+C and Ctrl+D must exit through useApp().exit() (which unmounts the
  // Ink tree and restores the terminal: cursor visible, raw mode off) instead
  // of a raw process.exit() that can leave the terminal broken. Pushing the
  // keys must cause the app to exit cleanly rather than keep rendering.
  for (const key of [Buffer.from('\u0003'), Buffer.from('\u0004')]) {
    const terminal = createTerminal(120);
    terminal.stdout.on('data', () => {});
    const instance = render(<App />, {
      stdout: terminal.stdout,
      stdin: terminal.stdin,
      stderr: terminal.stdout,
      patchConsole: false,
      exitOnCtrlC: false,
    });
    await new Promise((resolve) => setTimeout(resolve, 100));
    terminal.stdin.push(key);
    const exited = await Promise.race([
      instance.waitUntilExit().then(() => true),
      new Promise((resolve) => setTimeout(() => resolve(false), 1500)),
    ]);
    assert.ok(exited, `app must exit cleanly on ${key[0] === 3 ? 'Ctrl+C' : 'Ctrl+D'}`);
  }

  // Interactive palette: ink-select-input owns navigation (arrows, wraparound)
  // and Enter; ink-text-input owns text entry; no hand-rolled key handling.
  {
    const submitted: string[] = [];
    await renderPromptWithKeys([Buffer.from('/st'), Buffer.from('\u001b[B'), Buffer.from('\r')], (query) => submitted.push(query));
    assert.deepEqual(submitted, ['/stats'], 'down arrow then Enter should select /stats');
  }
  {
    const submitted: string[] = [];
    // Up arrow from the top wraps to the last filtered item.
    await renderPromptWithKeys([Buffer.from('/s'), Buffer.from('\u001b[A'), Buffer.from('\r')], (query) => submitted.push(query));
    assert.deepEqual(submitted, ['/stats'], 'up arrow should wrap to the last palette item');
  }
  {
    const submitted: string[] = [];
    // Digit fast-select runs the Nth filtered command and must NOT leave the
    // stray digit in the prompt (a second Enter would otherwise submit "2").
    await renderPromptWithKeys([Buffer.from('/s'), Buffer.from('2'), Buffer.from('\r')], (query) => submitted.push(query));
    assert.deepEqual(submitted, ['/sessions'], 'digit fast-select should execute the 2nd filtered command and clear the query');
  }
  {
    const submitted: string[] = [];
    // Plain text entry still submits through ink-text-input's onSubmit.
    await renderPromptWithKeys([Buffer.from('hello world'), Buffer.from('\r')], (query) => submitted.push(query));
    assert.deepEqual(submitted, ['hello world'], 'plain prompt entry should submit the typed text');
  }

  const frames = await captureStartupFrames();
  assert.ok(frames.length >= 4, `expected several startup frames, got ${frames.length}`);
  const firstFrame = frames[0];
  const lastFrame = frames[frames.length - 1];
  // The ASCII-art block font is gone; the reveal sweeps the gradient wordmark,
  // so progressive frames differ in total visible glyphs.
  const glyphCount = (frame: string) => frame.replace(/\s/g, '').length;
  assert.ok(glyphCount(firstFrame) < glyphCount(lastFrame), 'startup frames must reveal progressively more of the banner');
  assert.ok(lastFrame.includes('CLI Version'), 'final startup frame must show the complete banner');

  // Palette filter: typing "st" narrows to /status and /stats. Selection and
  // navigation are owned by ink-select-input, so the palette only needs the
  // query and an onSelect callback.
  const palette = await renderStatic(<CommandPalette query="/st" onSelect={() => {}} />, 120);
  assert.ok(palette.includes('/status'), 'palette missing /status for query "/st"');
  assert.ok(palette.includes('/stats'), 'palette missing /stats for query "/st"');
  assert.ok(!palette.includes('/connect'), 'palette should not show /connect for query "/st"');

  // Populated history renders the session rows through <Static>, which Ink
  // pins above the dynamic frame. Use the fixture logs so this is deterministic
  // regardless of the machine's real ~/.openpeach state.
  const fixtureReport = await aggregateSessionStatsFromDirectory(new URL('../test/fixtures/session-logs', import.meta.url).pathname);
  const historyPopulated = await renderSnapshot('history', 120, true, fixtureReport);
  assert.ok(historyPopulated.includes('Tokens saved'), 'history column header missing when populated');
  assert.ok(historyPopulated.includes('History'), 'history panel title missing when populated');
  // Each row carries a truncated session id (formatSessionId(..., 12) -> "id...").
  const rowCount = (historyPopulated.match(/\.\.\./g) ?? []).length;
  assert.ok(rowCount === fixtureReport.sessions.length, `history session rows missing from populated tab (got ${rowCount} of ${fixtureReport.sessions.length})`);

  // NO_COLOR / --no-color: brand color disabled means no SGR color escape
  // codes at all, while icons still render. (Ink's cursor-control sequences
  // are rendering mechanics, not brand colors — Ink suppresses them entirely
  // in CI, which the manual NO_COLOR verification covers.)
  setColorEnabled(false);
  const rawColorless = await renderRaw(<Snapshot tab="overview" populated={false} report={null} />, 120, false);
  assert.ok(!/\x1b\[[0-9;]*m/.test(rawColorless), 'NO_COLOR / --no-color TUI output must contain no color escape codes');
  assert.ok(rawColorless.includes('●'), 'icons must still render when colors are disabled');
  setColorEnabled(true);

  console.log('TUI render test passed.');
  console.log(`Startup animation: ${frames.length} distinct frames over ${REVEAL_TOTAL_MS}ms\n`);
  console.log('=== STARTUP FRAME 1 (reveal start) ===');
  console.log(frames[0]);
  if (frames.length >= 3) {
    console.log(`\n=== STARTUP FRAME ${Math.ceil(frames.length / 2)} (mid-reveal) ===`);
    console.log(frames[Math.ceil(frames.length / 2) - 1]);
  }
  console.log('\n=== STARTUP FRAME FINAL (reveal complete) ===');
  console.log(lastFrame);
  console.log('\n=== TAB: OVERVIEW ===');
  console.log(overview);
  console.log('\n=== TAB: HISTORY ===');
  console.log(history);
  console.log('\n=== TAB: HELP ===');
  console.log(help);
  console.log('\n=== PALETTE FILTER "/st" ===');
  console.log(palette);
  console.log('\n=== TAB: HISTORY (POPULATED, <Static> rows) ===');
  console.log(historyPopulated);
  console.log('\n=== NO_COLOR OVERVIEW (raw, no color escapes expected) ===');
  console.log(rawColorless);
}

async function renderStatic(element: React.ReactElement, columns: number): Promise<string> {
  return (await renderRaw(element, columns))
    .replace(/[\u001b\u0090\u009b][^\n]*/g, '')
    .split('\n')
    .filter((line) => line.trim().length > 0)
    .join('\n');
}

// Drive a real PromptBox with simulated keypresses and collect everything it
// submits. Verifies ink-select-input navigation (arrows with wraparound, Enter)
// and ink-text-input entry work together, including the digit fast-select path.
async function renderPromptWithKeys(keys: Buffer[], onSubmit: (query: string) => void): Promise<void> {
  const terminal = createTerminal(120);
  terminal.stdout.on('data', () => {});
  const instance = render(
    <WorkspaceContextProvider>
      <PromptBox onSubmit={onSubmit} />
    </WorkspaceContextProvider>,
    {
      stdout: terminal.stdout,
      stdin: terminal.stdin,
      stderr: terminal.stdout,
      patchConsole: false,
      exitOnCtrlC: false,
    }
  );
  await new Promise((resolve) => setTimeout(resolve, 100));
  for (const key of keys) {
    terminal.stdin.push(key);
    await new Promise((resolve) => setTimeout(resolve, 60));
  }
  await new Promise((resolve) => setTimeout(resolve, 100));
  instance.unmount();
  await new Promise((resolve) => setTimeout(resolve, 50));
}

async function renderRaw(element: React.ReactElement, columns: number, ttyStdin = true): Promise<string> {
  const terminal = createTerminal(columns, ttyStdin);
  const chunks: Buffer[] = [];
  terminal.stdout.on('data', (chunk: Buffer) => chunks.push(chunk));
  const instance = render(element, {
    stdout: terminal.stdout,
    stdin: terminal.stdin,
    stderr: terminal.stdout,
    patchConsole: false,
    exitOnCtrlC: false,
  });
  await new Promise((resolve) => setTimeout(resolve, 250));
  instance.unmount();
  await new Promise((resolve) => setTimeout(resolve, 50));
  return Buffer.concat(chunks).toString('utf8');
}

main().catch((error) => {
  console.error(error);
  process.exit(1);
});
