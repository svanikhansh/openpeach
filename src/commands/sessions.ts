import { Command } from 'commander';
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
  .action(async (options: { limit: string }) => {
    const limit = Number(options.limit);
    if (!Number.isInteger(limit) || limit < 1) {
      throw new Error('--limit must be a positive integer');
    }

    const report = await aggregateSessionStats();
    console.log(renderSessions(report.sessions, limit));
  });

export { formatNumber };
