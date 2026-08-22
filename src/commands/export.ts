import { Command } from 'commander';
import { promises as fs } from 'fs';
import { formatError, icons, palette } from '../brand.js';
import { aggregateSessionStats, SessionStatsReport } from '../lib/session-stats.js';
import { gumStyle } from '../lib/gum.js';

export function renderMarkdown(report: SessionStatsReport, generatedAt = new Date().toISOString()): string {
  const lines: string[] = [];
  lines.push('# OpenPeach savings report');
  lines.push('');
  lines.push(`Generated: ${generatedAt}`);
  lines.push('');
  lines.push('## All-time');
  lines.push(`- Sessions: ${report.allTime.sessions}`);
  lines.push(`- Interventions: ${report.allTime.interventions}`);
  lines.push(`- Tokens saved: ${report.allTime.tokensSaved}`);
  lines.push(`- Average tokens saved per intervention: ${report.allTime.averageTokensSavedPerIntervention}`);
  lines.push('');
  lines.push('## Last 7 days');
  lines.push(`- Sessions: ${report.last7Days.sessions}`);
  lines.push(`- Interventions: ${report.last7Days.interventions}`);
  lines.push(`- Tokens saved: ${report.last7Days.tokensSaved}`);
  lines.push('');
  lines.push('## By tool');
  const toolNames = Object.keys(report.byTool);
  if (toolNames.length === 0) {
    lines.push('No tool interventions recorded.');
  } else {
    lines.push('| Tool | All-time interventions | All-time tokens saved | 7d interventions | 7d tokens saved |');
    lines.push('|---|---|---|---|---|');
    for (const toolName of toolNames) {
      const tool = report.byTool[toolName];
      lines.push(`| ${toolName} | ${tool.allTime.interventions} | ${tool.allTime.tokensSaved} | ${tool.last7Days.interventions} | ${tool.last7Days.tokensSaved} |`);
    }
  }
  lines.push('');
  lines.push('## Sessions');
  if (report.sessions.length === 0) {
    lines.push('No sessions recorded yet.');
  } else {
    lines.push('| Session | Date | Interventions | Tokens saved |');
    lines.push('|---|---|---|---|');
    for (const session of report.sessions) {
      lines.push(`| ${session.sessionId} | ${session.date} | ${session.interventions} | ${session.tokensSaved} |`);
    }
  }
  return lines.join('\n');
}

export const exportCommand = new Command('export')
  .description('Generate a shareable savings report (md or json)')
  .option('--format <format>', 'Output format: md or json', 'md')
  .option('--out <path>', 'Write the report to a file instead of stdout')
  .action(async (options: { format: string; out?: string }) => {
    const format = options.format.toLowerCase();
    if (format !== 'md' && format !== 'json') {
      console.log(formatError(`Invalid --format value: ${options.format}.`, 'Use md or json, e.g. --format json.'));
      process.exitCode = 1;
      return;
    }

    const report = await aggregateSessionStats();
    const output = format === 'json' ? JSON.stringify(report, null, 2) : renderMarkdown(report);

    if (options.out) {
      try {
        await fs.writeFile(options.out, output + '\n');
        console.log(gumStyle(`${icons.success} Saved ${format} report to ${options.out}.`, palette.success, { bold: true }));
      } catch {
        console.log(formatError(`Unable to write ${options.out}.`, 'Check the path and permissions and try again.'));
        process.exitCode = 1;
      }
      return;
    }

    console.log(output);
  });
