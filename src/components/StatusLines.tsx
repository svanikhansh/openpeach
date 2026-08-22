import React from 'react';
import { Box, Text } from 'ink';
import { useWorkspaceContext } from './WorkspaceContext.js';
import { palette, theme } from '../theme.js';

export function StatusLines() {
  const { isConnected, sessionStats, currentSessionId, history, loading } = useWorkspaceContext();
  const tokensSaved = sessionStats?.tokensSaved ?? 0;
  const interventions = sessionStats?.interventions ?? 0;
  const currentTrend = history?.last7Days.tokensSaved ?? 0;
  const priorTrend = history?.prior7Days.tokensSaved ?? 0;
  const delta = currentTrend - priorTrend;
  const trendColor = delta >= 0 ? palette.success : palette.warning;

  return (
    <Box flexDirection="column" paddingTop={1} paddingBottom={1}>
      <Text color={palette.muted}>Version 0.2.0 ・ Commit dev-build</Text>

      <Box flexDirection="column" paddingTop={1}>
        <Text color={palette.accent}>
          <Text color={loading ? palette.muted : isConnected ? palette.success : palette.muted}>●</Text>{' '}
          {loading ? 'Reading workspace' : isConnected ? 'Hook: Connected' : 'Hook: Not connected'}
        </Text>
        <Text color={palette.accent}>
          <Text color={palette.primary}>●</Text> Active Interceptors: PostToolUse (Bash, Read, Grep)
        </Text>
        <Text color={palette.accent}>
          <Text color={palette.secondary}>●</Text> Session: {currentSessionId ? (currentSessionId.length > 8 ? currentSessionId.slice(0, 8) + '...' : currentSessionId) : 'none'}
        </Text>
      </Box>

      <Box paddingTop={1} flexDirection="column">
        <Text color={palette.muted}>
          Savings Engine: {loading ? theme.muted('Reading') : isConnected ? theme.success('Active') : theme.muted('Inactive')} ・ Tokens intercepted: {tokensSaved} ・ Interventions: {interventions}
        </Text>
        {loading ? (
          <Text color={palette.muted}>Reading session history{loading} </Text>
        ) : history && history.allTime.interventions === 0 ? (
          <Text color={palette.muted}>No savings yet. Run `peach connect` to start recording.</Text>
        ) : (
          <Text color={palette.muted}>
            7-day trend: <Text color={trendColor}>{currentTrend} saved</Text> vs {priorTrend} prior ({delta >= 0 ? '+' : ''}{delta})
          </Text>
        )}
      </Box>
    </Box>
  );
}
