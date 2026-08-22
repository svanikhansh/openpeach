import { Command } from 'commander';
import { brand } from '../brand.js';
import { aggregateSessionStats, formatSessionId, SessionSummary } from '../lib/session-stats.js';

function formatNumber(value: number): string {
  return value.toLocaleString('en-US');
}

export function renderSessions(sessions: SessionSummary[], limit: number): string {
  const selected = sessions.slice(0, limit);
  if (selected.length === 0) return 'No sessions recorded yet.';

  const lines = [
    'Session ID                 Date          Interventions  Tokens saved',
    '-------------------------  ------------  -------------  ------------',
  ];

  for (const session of selected) {
    lines.push(
      `${formatSessionId(session.sessionId).padEnd(25)}  ${session.date.padEnd(12)}  ${formatNumber(session.interventions).padStart(13)}  ${formatNumber(session.tokensSaved).padStart(12)}`
    );
  }

  return lines.join('\n');
}

export const sessionsCommand = new Command('sessions')
  .description('List recent OpenPeach intervention sessions')
  .option('--limit <number>', 'Maximum sessions to list', '10')
  .option('--json', 'Print machine-readable JSON')
  .action(async (options: { limit: string; json?: boolean }) => {
    const limit = Number(options.limit);
    if (!Number.isInteger(limit) || limit < 1) {
      console.log(brand.failure('Invalid --limit value.'));
      console.log(brand.indent('Fix: provide a positive integer, e.g. --limit 5.'));
      process.exitCode = 1;
      return;
    }

    const report = await aggregateSessionStats();
    if (options.json) {
      console.log(JSON.stringify({ limit, sessions: report.sessions.slice(0, limit) }, null, 2));
      return;
    }
    console.log(renderSessions(report.sessions, limit));
  });

export { formatNumber };
