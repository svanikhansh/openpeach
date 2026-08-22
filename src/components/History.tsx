import React from 'react';
import { Box, Static, Text } from 'ink';
import { formatSessionId, SessionStatsReport } from '../lib/session-stats.js';
import { palette } from '../brand.js';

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

export function SavingsTrend({ report, loading = false, focused = false }: { report: SessionStatsReport | null; loading?: boolean; focused?: boolean }) {
  const borderColor = focused ? palette.primary : palette.muted;
  const panel = (children: React.ReactNode) => (
    <Box borderStyle="round" borderColor={borderColor} flexDirection="column" marginTop={1} paddingX={1}>
      {children}
    </Box>
  );

  if (loading) {
    return panel(<Text color={palette.muted}>Savings trend: reading session history...</Text>);
  }
  if (!report) return null;

  const current = report.last7Days.tokensSaved;
  const prior = report.prior7Days.tokensSaved;
  const maximum = Math.max(current, prior);

  return panel(
    <>
      <Text color={palette.primary}>Savings trend</Text>
      {report.allTime.interventions === 0 ? (
        <Text color={palette.muted}>No savings yet. Run `peach connect` to start recording.</Text>
      ) : (
        <>
          <Text color={palette.muted}>This 7d  <Text color={palette.success}>{bars(current, maximum)}</Text> {formatNumber(current)} tokens</Text>
          <Text color={palette.muted}>Prior 7d <Text color={palette.secondary}>{bars(prior, maximum)}</Text> {formatNumber(prior)} tokens ({formatDelta(current, prior)})</Text>
        </>
      )}
    </>
  );
}

export function History({ report, loading = false, focused = false }: { report: SessionStatsReport | null; loading?: boolean; focused?: boolean }) {
  const borderColor = focused ? palette.primary : palette.muted;
  const panel = (children: React.ReactNode) => (
    <Box borderStyle="round" borderColor={borderColor} flexDirection="column" marginTop={1} paddingX={1}>
      {children}
    </Box>
  );

  if (loading) {
    return panel(
      <>
        <Text color={palette.primary}>History</Text>
        <Text color={palette.muted}>Reading session history...</Text>
      </>
    );
  }

  const sessions = report?.sessions.slice(0, 5) ?? [];
  if (!report || sessions.length === 0) {
    return panel(
      <>
        <Text color={palette.primary}>History</Text>
        <Text color={palette.muted}>No sessions recorded yet. Run `peach connect` to get started.</Text>
      </>
    );
  }

  // Session rows are finalized data that never change once logged, so they
  // render through <Static> — Ink pins static content above the dynamic frame,
  // so it is never re-rendered (no flicker) while the live savings counter
  // updates elsewhere in the TUI. The bordered panel keeps the title and the
  // column header, which describe the static rows above it.
  return (
    <>
      <Static items={sessions}>
        {(session) => (
          <Text key={session.sessionId} color={palette.accent}>
            {formatSessionId(session.sessionId, 12).padEnd(16)} {session.date.padEnd(11)} {formatNumber(session.interventions).padStart(13)} {formatNumber(session.tokensSaved).padStart(13)}
          </Text>
        )}
      </Static>
      {panel(
        <>
          <Text color={palette.primary}>History</Text>
          <Text color={palette.muted}>Session ID       Date        Interventions  Tokens saved</Text>
        </>
      )}
    </>
  );
}
