import React, { useCallback, useState } from 'react';
import { Box, Text, useApp, useInput } from 'ink';
import { Banner } from './components/Banner.js';
import { StatusLines } from './components/StatusLines.js';
import { WorkspaceContextDisplay, WorkspaceContextProvider, useWorkspaceContext } from './components/WorkspaceContext.js';
import { QuickCommands } from './components/QuickCommands.js';
import { PromptBox } from './components/PromptBox.js';
import { ShortcutBar } from './components/ShortcutBar.js';
import { connectProject } from './commands/connect.js';
import { History, SavingsTrend } from './components/History.js';
import { palette } from './theme.js';

const QUICK_COMMANDS = ['/connect', '/disconnect', '/status', '/sessions', '/clean', '/stats', '/hooks', '/clear'];
const MAX_ACTIVITY_ITEMS = 6;

function ActivityFeed({ items }: { items: string[] }) {
  if (items.length === 0) return null;

  return (
    <Box flexDirection="column" marginTop={1}>
      {items.map((item, index) => (
        <Text key={`${item}-${index}`} color={index === items.length - 1 ? palette.accent : palette.muted}>
          {item}
        </Text>
      ))}
    </Box>
  );
}

function TuiContent() {
  const { exit } = useApp();
  const { isConnected, projectPath, sessionStats, currentSessionId, refresh, history, loading } = useWorkspaceContext();
  const [activity, setActivity] = useState<string[]>([]);

  const addActivity = useCallback((message: string) => {
    setActivity((items) => [...items, message].slice(-MAX_ACTIVITY_ITEMS));
  }, []);

  const handleCommand = useCallback(async (input: string) => {
    const command = input.trim().toLowerCase();
    const commandWithSlash = command.startsWith('/') ? command : `/${command}`;
    const normalized = /^\/[1-8]$/.test(commandWithSlash)
      ? QUICK_COMMANDS[Number(commandWithSlash.slice(1)) - 1]
      : commandWithSlash;

    if (normalized === '/clear') {
      setActivity([]);
      return;
    }

    if (normalized === '/connect') {
      addActivity('> /connect');
      try {
        const result = await connectProject();
        addActivity(result.message);
        refresh();
      } catch {
        addActivity('Unable to update .claude/settings.json.');
      }
      return;
    }

    if (normalized === '/disconnect') {
      addActivity('> /disconnect');
      addActivity('Use `peach disconnect` from a shell to edit project settings.');
      return;
    }

    if (normalized === '/status') {
      addActivity('> /status');
      addActivity(`OpenPeach: ${isConnected ? 'connected' : 'not connected'} · today: ${history?.today.interventions ?? 0} interventions · ${history?.today.tokensSaved ?? 0} tokens saved`);
      return;
    }

    if (normalized === '/sessions') {
      addActivity('> /sessions');
      addActivity(`Recent sessions: ${history?.sessions.length ?? 0} logged`);
      return;
    }

    if (normalized === '/clean') {
      addActivity('> /clean');
      addActivity('Use `peach clean --older-than <days>` from a shell to preview old logs.');
      return;
    }

    if (normalized === '/stats') {
      addActivity('> /stats');
      addActivity(
        `Session ${currentSessionId ?? 'none'} · ${sessionStats.interventions} interventions · ~${sessionStats.tokensSaved} tokens saved`
      );
      return;
    }

    if (normalized === '/hooks') {
      addActivity('> /hooks');
      addActivity(
        isConnected
          ? `PostToolUse active for Bash, Read, Grep${projectPath ? ` · ${projectPath}` : ''}`
          : 'PostToolUse is not connected. Run /connect after initializing Claude Code.'
      );
      return;
    }

    if (normalized.startsWith('/')) {
      addActivity(`Unknown command: ${normalized}. Try /connect, /disconnect, /status, /sessions, /clean, /stats, /hooks, or /clear.`);
      return;
    }

    addActivity(`Prompt received: ${input.trim()}`);
  }, [addActivity, currentSessionId, history, isConnected, projectPath, refresh, sessionStats]);

  useInput((input, key) => {
    if (key.ctrl && input === 'c') {
      exit();
    }

    if (key.ctrl && input === 'r') {
      refresh();
      addActivity('Workspace status refreshed.');
    }
  });

  return (
    <Box
      flexDirection="column"
      height="100%"
      width="100%"
      justifyContent="space-between"
      paddingY={1}
    >
      <Box flexDirection="column">
        <Banner />
        <StatusLines />
      </Box>

      <Box flexDirection="column">
        <ActivityFeed items={activity} />
        <QuickCommands />
        <WorkspaceContextDisplay />
        <SavingsTrend report={history} loading={loading} />
        <History report={history} loading={loading} />
        <PromptBox onSubmit={handleCommand} />
        <ShortcutBar />
      </Box>
    </Box>
  );
}

export function App() {
  return (
    <WorkspaceContextProvider>
      <TuiContent />
    </WorkspaceContextProvider>
  );
}
