import React, { createContext, useContext, useEffect, useState, useMemo } from 'react';
import { Box, Text } from 'ink';
import os from 'os';
import { execFileSync } from 'child_process';
import { useHookState } from '../hooks/useHookState.js';
import { useSessionHistory } from '../hooks/useSessionHistory.js';
import { SessionStatsReport } from '../lib/session-stats.js';
import { icons, palette } from '../brand.js';
import { useTuiLoading } from '../hooks/useTuiLoading.js';

interface WorkspaceContextValue {
  cwd: string;
  refresh: () => void;
  branch: string;
  dirty: boolean;
  projectPath: string | null;
  isConnected: boolean;
  sessionStats: {
    interventions: number;
    tokensSaved: number;
    lastIntervention: string | null;
  };
  currentSessionId: string | null;
  history: SessionStatsReport | null;
  loading: boolean;
}

const WorkspaceContext = createContext<WorkspaceContextValue | null>(null);

export function useWorkspaceContext() {
  const context = useContext(WorkspaceContext);
  if (!context) {
    throw new Error('useWorkspaceContext must be used within a WorkspaceContextProvider');
  }
  return context;
}

function getWorkspaceContext(): { cwd: string; branch: string; dirty: boolean } {
  const home = os.homedir();
  const cwd = process.cwd().startsWith(home) ? '~' + process.cwd().slice(home.length) : process.cwd();
  let branch = 'unknown';
  let dirty = false;

  try {
    branch = execFileSync('git', ['branch', '--show-current'], {
      cwd: process.cwd(),
      encoding: 'utf8',
      stdio: ['pipe', 'pipe', 'ignore'],
    }).trim();

    const status = execFileSync('git', ['status', '--porcelain'], {
      cwd: process.cwd(),
      encoding: 'utf8',
      stdio: ['pipe', 'pipe', 'ignore'],
    }).trim();

    dirty = status.length > 0;
  } catch {
    // Not a git repository or git is unavailable.
  }

  return { cwd, branch, dirty };
}

export function WorkspaceContextProvider({ children }: { children: React.ReactNode }) {
  const hookState = useHookState();
  const [refreshToken, setRefreshToken] = useState(0);
  const historyState = useSessionHistory(refreshToken);
  const [gitInfo, setGitInfo] = useState<{ cwd: string; branch: string; dirty: boolean } | null>(null);

  // Compute git info once on mount (async to avoid blocking render)
  useEffect(() => {
    setGitInfo(getWorkspaceContext());
  }, [refreshToken]);

  const contextValue = useMemo(
    () => ({
      cwd: gitInfo?.cwd ?? process.cwd(),
      refresh: () => {
        setRefreshToken((value) => value + 1);
        hookState.refresh();
      },
      branch: gitInfo?.branch ?? 'unknown',
      dirty: gitInfo?.dirty ?? false,
      projectPath: hookState.projectPath,
      isConnected: hookState.isConnected,
      sessionStats: hookState.sessionStats,
      currentSessionId: hookState.currentSessionId,
      history: historyState.report,
      loading: hookState.loading || historyState.loading,
    }),
    [gitInfo, historyState, hookState]
  );

  return (
    <WorkspaceContext.Provider value={contextValue}>
      {children}
    </WorkspaceContext.Provider>
  );
}

export function WorkspaceContextDisplay() {
  const { cwd, branch, dirty, isConnected, sessionStats, currentSessionId, loading } = useWorkspaceContext();
  const loadingFrame = useTuiLoading(loading);

  return (
    <Box paddingTop={1}>
      <Text color={palette.muted}>
        {cwd} [<Text color={palette.primary}>git: {branch}</Text>
        {dirty ? ' *' : ''}]
      </Text>
      <Text color={palette.muted}>
        {loading ? (
          <><Text color={palette.muted}>{icons.connected} Reading workspace{loadingFrame}</Text></>
        ) : isConnected ? (
          <><Text color={palette.success}>{icons.connected} Hook: Connected</Text></>
        ) : (
          <><Text color={palette.muted}>{icons.disconnected} Hook: Not connected (run peach connect)</Text></>
        )}
      </Text>
      {currentSessionId && (
        <Text color={palette.muted}>
          Session: {currentSessionId.length > 8 ? currentSessionId.slice(0, 8) + '...' : currentSessionId} ・ Interventions: {sessionStats.interventions} ・ Tokens saved: ~{sessionStats.tokensSaved}
        </Text>
      )}
    </Box>
  );
}
