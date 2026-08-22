#!/usr/bin/env node
import { program } from 'commander';
import { connectCommand } from './commands/connect.js';
import { hookPostToolUseCommand } from './commands/hook-posttooluse.js';
import { authCommandList } from './commands/auth.js';
import { statsCommand } from './commands/stats.js';
import { doctorCommand } from './commands/doctor.js';
import { disconnectCommand } from './commands/disconnect.js';
import { statusCommand } from './commands/status.js';
import { sessionsCommand } from './commands/sessions.js';
import { cleanCommand } from './commands/clean.js';

program
  .name('peach')
  .description('OpenPeach CLI - Token optimization for Claude Code')
  .version('0.1.0');

program.addCommand(connectCommand);
program.addCommand(disconnectCommand);
program.addCommand(statusCommand);
program.addCommand(sessionsCommand);
program.addCommand(cleanCommand);
program.addCommand(hookPostToolUseCommand);
for (const command of authCommandList) {
  program.addCommand(command);
}
program.addCommand(statsCommand);
program.addCommand(doctorCommand);

program.parseAsync(process.argv).catch((err) => {
  console.error(err);
  process.exit(1);
});