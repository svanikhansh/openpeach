import React from 'react';
import { Box, Text } from 'ink';
import { formatSessionId, SessionStatsReport } from '../lib/session-stats.js';
import { palette, theme } from '../theme.js';

function formatNumber(value: number): string {
  return value.toLocaleString('en-US');
}

function formatDelta(current: number, prior: number): string {
  const difference = current - prior;
  const sign = difference > 0 ? '+' : '';
  return `${sign}${formatNumber(difference)}`;
}

function bars(value: number, maximum: number): string {
  if (value === 0 || maximum === 0) return '-';
  return '#'.repeat(Math.max(1, Math.round((value / maximum) * 10)));
}

export function SavingsTrend({ report, loading = false }: { report: SessionStatsReport | null; loading?: boolean }) {
  if (loading) {
    return <Text color={palette.muted}>Savings trend: reading session history...</Text>;
  }
  if (!report) return null;

  const current = report.last7Days.tokensSaved;
  const prior = report.prior7Days.tokensSaved;
  const maximum = Math.max(current, prior);

  return (
    <Box flexDirection="column" marginTop={1}>
      <Text color={palette.primary}>Savings trend</Text>
      {report.allTime.interventions === 0 ? (
        <Text color={palette.muted}>No savings yet. Run `peach connect` to start recording.</Text>
      ) : (
        <>
          <Text color={palette.muted}>This 7d  {theme.success(bars(current, maximum))} {formatNumber(current)} tokens</Text>
          <Text color={palette.muted}>Prior 7d {theme.secondary(bars(prior, maximum))} {formatNumber(prior)} tokens ({formatDelta(current, prior)})</Text>
        </>
      )}
    </Box>
  );
}

export function History({ report, loading = false }: { report: SessionStatsReport | null; loading?: boolean }) {
  if (loading) {
    return (
      <Box flexDirection="column" marginTop={1}>
        <Text color={palette.primary}>History</Text>
        <Text color={palette.muted}>Reading session history...</Text>
      </Box>
    );
  }

  const sessions = report?.sessions.slice(0, 5) ?? [];
  if (!report || sessions.length === 0) {
    return (
      <Box flexDirection="column" marginTop={1}>
        <Text color={palette.primary}>History</Text>
        <Text color={palette.muted}>No sessions recorded yet. Run `peach connect` to get started.</Text>
      </Box>
    );
  }

  return (
    <Box flexDirection="column" marginTop={1}>
      <Text color={palette.primary}>History</Text>
      <Text color={palette.muted}>Session ID       Date        Interventions  Tokens saved</Text>
      {sessions.map((session) => (
        <Text key={session.sessionId} color={palette.accent}>
          {formatSessionId(session.sessionId, 12).padEnd(16)} {session.date.padEnd(11)} {formatNumber(session.interventions).padStart(13)} {formatNumber(session.tokensSaved).padStart(13)}
        </Text>
      ))}
    </Box>
  );
}
