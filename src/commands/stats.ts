import { Command } from 'commander';
import { brand, palette } from '../brand.js';
import { aggregateSessionStats, SessionStatsReport } from '../lib/session-stats.js';
import { gumEnabled, gumStyle, gumTable } from '../lib/gum.js';

function formatNumber(value: number): string {
  return value.toLocaleString('en-US');
}

function formatPeriod(report: SessionStatsReport, period: 'allTime' | 'last7Days'): string[] {
  const stats = report[period];
  return [
    `Sessions:                         ${formatNumber(stats.sessions)}`,
    `Interventions:                   ${formatNumber(stats.interventions)}`,
    `Tokens saved:                    ${formatNumber(stats.tokensSaved)}`,
    `Average tokens saved/intervention: ${stats.averageTokensSavedPerIntervention.toFixed(2)}`,
  ];
}

function renderTable(report: SessionStatsReport): string {
  const toolNames = Object.keys(report.byTool);
  const lines = [
    'OpenPeach Session Statistics',
    '============================',
    '',
    'Metric                              All-time       Last 7 days',
    '----------------------------------  -------------  -------------',
    `Sessions                            ${formatNumber(report.allTime.sessions).padStart(13)}  ${formatNumber(report.last7Days.sessions).padStart(13)}`,
    `Interventions                      ${formatNumber(report.allTime.interventions).padStart(13)}  ${formatNumber(report.last7Days.interventions).padStart(13)}`,
    `Tokens saved                       ${formatNumber(report.allTime.tokensSaved).padStart(13)}  ${formatNumber(report.last7Days.tokensSaved).padStart(13)}`,
    `Average tokens saved/intervention  ${report.allTime.averageTokensSavedPerIntervention.toFixed(2).padStart(13)}  ${report.last7Days.averageTokensSavedPerIntervention.toFixed(2).padStart(13)}`,
    '',
    'By tool                            All-time       Last 7 days',
    '----------------------------------  -------------  -------------',
  ];

  if (toolNames.length === 0) {
    lines.push('No tool interventions recorded.');
  } else {
    for (const toolName of toolNames) {
      const tool = report.byTool[toolName];
      lines.push(
        `${toolName.padEnd(34)}  ${`${formatNumber(tool.allTime.interventions)} interventions / ${formatNumber(tool.allTime.tokensSaved)} tokens`.padEnd(13)}  ${`${formatNumber(tool.last7Days.interventions)} interventions / ${formatNumber(tool.last7Days.tokensSaved)} tokens`}`
      );
    }
  }

  return lines.join('\n');
}

export const statsCommand = new Command('stats')
  .description('Show aggregate OpenPeach session statistics')
  .option('--json', 'Print machine-readable JSON')
  .action(async (options: { json?: boolean }) => {
    const report = await aggregateSessionStats();

    if (options.json) {
      console.log(JSON.stringify(report, null, 2));
      return;
    }

    if (report.allTime.sessions === 0) {
      console.log(gumStyle('No sessions recorded yet. Run `peach connect` in a project to get started.', palette.muted));
      return;
    }

    if (!gumEnabled()) {
      console.log(brand.primary(renderTable(report)));
      return;
    }

    // Gum path: styled title plus proper tables (only ever used on a TTY;
    // piped output takes the plain-text branch above).
    console.log(gumStyle('OpenPeach Session Statistics', palette.accent, { bold: true }));
    console.log(gumTable(
      ['Metric', 'All-time', 'Last 7 days'],
      [
        ['Sessions', formatNumber(report.allTime.sessions), formatNumber(report.last7Days.sessions)],
        ['Interventions', formatNumber(report.allTime.interventions), formatNumber(report.last7Days.interventions)],
        ['Tokens saved', formatNumber(report.allTime.tokensSaved), formatNumber(report.last7Days.tokensSaved)],
        ['Average tokens saved/intervention', report.allTime.averageTokensSavedPerIntervention.toFixed(2), report.last7Days.averageTokensSavedPerIntervention.toFixed(2)],
      ]
    ));
    console.log('');
    console.log(gumStyle('By tool', palette.accent, { bold: true }));
    const toolNames = Object.keys(report.byTool);
    if (toolNames.length === 0) {
      console.log(gumStyle('No tool interventions recorded.', palette.muted));
    } else {
      console.log(gumTable(
        ['Tool', 'All-time interventions', 'All-time tokens', '7d interventions', '7d tokens'],
        toolNames.map((toolName) => {
          const tool = report.byTool[toolName];
          return [
            toolName,
            String(tool.allTime.interventions),
            String(tool.allTime.tokensSaved),
            String(tool.last7Days.interventions),
            String(tool.last7Days.tokensSaved),
          ];
        })
      ));
    }
  });

export { formatPeriod, renderTable };
