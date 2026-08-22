#!/usr/bin/env node
import React from 'react';
import { render } from 'ink';
import { program } from 'commander';
import { App } from './App.js';
import { printHelp, printVersion } from './commands/help.js';
import { exportCommand } from './commands/export.js';
import { setColorEnabled } from './brand.js';
import { connectCommand } from './commands/connect.js';
import { hookPostToolUseCommand } from './commands/hook-posttooluse.js';
import { authCommandList } from './commands/auth.js';
import { statsCommand } from './commands/stats.js';
import { doctorCommand } from './commands/doctor.js';
import { disconnectCommand } from './commands/disconnect.js';
import { statusCommand } from './commands/status.js';
import { sessionsCommand } from './commands/sessions.js';
import { cleanCommand } from './commands/clean.js';
import { formatError } from './brand.js';

program
  .name('peach')
  .description('OpenPeach CLI — token optimization for Claude Code')
  .version('0.2.0')
  .helpOption(false); // Branded help replaces commander's default --help output.

program.addCommand(connectCommand);
program.addCommand(disconnectCommand);
program.addCommand(exportCommand);
program.addCommand(statusCommand);
program.addCommand(sessionsCommand);
program.addCommand(cleanCommand);
program.addCommand(hookPostToolUseCommand);
for (const command of authCommandList) {
  program.addCommand(command);
}
program.addCommand(statsCommand);
program.addCommand(doctorCommand);

const rawArgs = process.argv.slice(2);

// --no-color applies anywhere in argv (including bare TUI launch) and must
// be applied before any command action runs. NO_COLOR is honored by chalk
// and the gradient wrappers automatically.
const hasNoColor = rawArgs.includes('--no-color');
const args = rawArgs.filter((arg) => arg !== '--no-color');
if (hasNoColor) {
  setColorEnabled(false);
}

if (args.length === 0) {
  // Bare `peach` launches the TUI, same as `openpeach`.
  render(React.createElement(App));
} else if (args[0] === '--version' || args[0] === '-V') {
  // `peach --version` doubles as a fast environment check.
  printVersion();
  process.exit(0);
} else if (args[0] === '--help' || args[0] === '-h' || args[0] === 'help') {
  if (args[0] === 'help' && args.length > 1) {
    const subcommand = program.commands.find((command) => command.name() === args[1]);
    if (subcommand) {
      subcommand.outputHelp();
      process.exit(0);
    }
    console.log(formatError(`Unknown command: ${args[1]}`, 'Run `peach --help` to see available commands.'));
    process.exit(1);
  }
  printHelp();
  process.exit(0);
} else {
  program.parseAsync(args, { from: 'user' }).catch((err) => {
    console.error(err instanceof Error ? err.message : err);
    process.exit(1);
  });
}
