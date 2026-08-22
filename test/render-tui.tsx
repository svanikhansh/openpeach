#!/usr/bin/env node
import assert from 'assert/strict';
import React from 'react';
import { PassThrough } from 'stream';
import { render } from 'ink';
import { Banner } from '../src/components/Banner.js';
import { History, SavingsTrend } from '../src/components/History.js';
import { QuickCommands } from '../src/components/QuickCommands.js';
import { ShortcutBar } from '../src/components/ShortcutBar.js';
import { aggregateSessionStats } from '../src/lib/session-stats.js';

function createTerminal(columns: number) {
  const stdout = new PassThrough() as PassThrough & { columns: number; rows: number };
  const stdin = new PassThrough() as PassThrough & {
    isTTY: boolean;
    setRawMode: (enabled: boolean) => PassThrough;
  };
  stdout.columns = columns;
  stdout.rows = 40;
  stdin.isTTY = true;
  stdin.setRawMode = () => stdin;
  return { stdout, stdin };
}

function stripAnsi(value: string): string {
  return value
    .replace(/[\u001B\u009B][[\]()#;?]*(?:(?:(?:[a-zA-Z\d]*(?:;[-a-zA-Z\d/#&.:=?%@~_]+)*)?\u0007)|(?:(?:\d{1,4}(?:;\d{0,4})*)?[\dA-PR-TZcf-nq-uy=><~]))/g, '')
    .replace(/\u001b\[[0-?]*[ -/]*[@-~]/g, '')
    .replace(/\r/g, '')
    .replace(/\u001b\].*?(?:\u0007|\u001b\\)/g, '')
    .replace(/\u001b./g, '');
}

function Snapshot({ populated, report }: { columns: number; populated: boolean; report: Awaited<ReturnType<typeof aggregateSessionStats>> | null }) {
  return (
    <>
      <Banner />
      <QuickCommands />
      <SavingsTrend report={populated ? report : null} />
      <History report={populated ? report : null} />
      <ShortcutBar />
    </>
  );
}

async function renderSnapshot(columns: number, populated: boolean, report: Awaited<ReturnType<typeof aggregateSessionStats>> | null): Promise<string> {
  const terminal = createTerminal(columns);
  const chunks: Buffer[] = [];
  terminal.stdout.on('data', (chunk: Buffer) => chunks.push(chunk));
  const instance = render(<Snapshot populated={populated} report={report} />, {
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

async function main() {
  const report = await aggregateSessionStats();
  const widePopulated = await renderSnapshot(120, true, report);
  const narrowPopulated = await renderSnapshot(70, true, report);
  const wideEmpty = await renderSnapshot(120, false, null);

  assert.ok(widePopulated.includes('Welcome to OpenPeach'), 'wide banner missing from output');
  assert.ok(widePopulated.includes('Quick commands'), 'quick commands missing from output');
  assert.ok(widePopulated.includes('Ctrl+C'), 'shortcut bar missing from output');
  assert.ok(widePopulated.includes('History'), 'history panel missing from output');
  assert.ok(narrowPopulated.includes('OPENPEACH'), 'compact banner missing from narrow output');
  assert.ok(wideEmpty.includes('No sessions recorded yet'), 'empty history message missing from output');

  console.log('TUI render test passed.');
  console.log('=== WIDE POPULATED (120 columns) ===');
  console.log(widePopulated);
  console.log('=== NARROW POPULATED (70 columns) ===');
  console.log(narrowPopulated);
  console.log('=== WIDE EMPTY (120 columns) ===');
  console.log(wideEmpty);
}

main().catch((error) => {
  console.error(error);
  process.exit(1);
});
