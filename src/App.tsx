import React, { useCallback, useRef, useState } from 'react';
import { Box, Text, useApp, useInput, useStdin } from 'ink';
import { WorkspaceContextDisplay, WorkspaceContextProvider, useWorkspaceContext } from './components/WorkspaceContext.js';
import { PromptBox } from './components/PromptBox.js';
import { ShortcutBar } from './components/ShortcutBar.js';
import { connectProject } from './commands/connect.js';
import { TabBar, TabContent, TabId } from './components/Tabs.js';
import { Toasts, ToastItem, ToastKind } from './components/Toasts.js';
import { QUICK_COMMANDS } from './components/CommandPalette.js';
import { useStartupReveal } from './hooks/useStartupReveal.js';
import { formatError, icons, palette } from './brand.js';

const MAX_ACTIVITY_ITEMS = 6;
const MAX_TOASTS = 3;
const TAB_ORDER: TabId[] = ['overview', 'history', 'help'];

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
  const { isRawModeSupported } = useStdin();
  const { isConnected, projectPath, sessionStats, currentSessionId, refresh, history, loading } = useWorkspaceContext();
  const [activity, setActivity] = useState<string[]>([]);
  const [toasts, setToasts] = useState<ToastItem[]>([]);
  const [tab, setTab] = useState<TabId>('overview');
  const toastIdRef = useRef(0);
  const reveal = useStartupReveal();

  const addActivity = useCallback((message: string) => {
    setActivity((items) => [...items, message].slice(-MAX_ACTIVITY_ITEMS));
  }, []);

  const pushToast = useCallback((kind: ToastKind, message: string) => {
    toastIdRef.current += 1;
    const toast = { id: toastIdRef.current, kind, message };
    setToasts((items) => [...items, toast].slice(-MAX_TOASTS));
  }, []);

  const dismissToast = useCallback((id: number) => {
    setToasts((items) => items.filter((toast) => toast.id !== id));
  }, []);

  const cycleTab = useCallback((direction: 1 | -1) => {
    setTab((current) => {
      const index = TAB_ORDER.indexOf(current);
      return TAB_ORDER[(index + direction + TAB_ORDER.length) % TAB_ORDER.length];
    });
  }, []);

  const handleCommand = useCallback(async (input: string) => {
    const command = input.trim().toLowerCase();
    const commandWithSlash = command.startsWith('/') ? command : `/${command}`;
    const normalized = /^\/[1-8]$/.test(commandWithSlash)
      ? QUICK_COMMANDS[Number(commandWithSlash.slice(1)) - 1]
      : commandWithSlash;

    if (normalized === '/clear') {
      setActivity([]);
      pushToast('info', 'Activity cleared.');
      return;
    }

    if (normalized === '/connect') {
      addActivity('> /connect');
      try {
        const result = await connectProject();
        if (result.connected) {
          pushToast('success', result.message);
        } else {
          pushToast('error', formatError('No .claude directory found.', 'Run `claude init` or create .claude/ first.'));
        }
        refresh();
      } catch {
        pushToast('error', formatError('Failed to update .claude/settings.json.', 'Check the file permissions and try again.'));
      }
      return;
    }

    if (normalized === '/disconnect') {
      addActivity('> /disconnect');
      pushToast('info', 'Run `peach disconnect` from a shell to edit project settings.');
      return;
    }

    if (normalized === '/status') {
      addActivity('> /status');
      const message = `OpenPeach: ${isConnected ? 'connected' : 'not connected'} ${icons.bullet} today: ${history?.today.interventions ?? 0} interventions ${icons.bullet} ${history?.today.tokensSaved ?? 0} tokens saved`;
      addActivity(message);
      pushToast('info', message);
      return;
    }

    if (normalized === '/sessions') {
      addActivity('> /sessions');
      addActivity(`Recent sessions: ${history?.sessions.length ?? 0} logged`);
      pushToast('info', `Recent sessions: ${history?.sessions.length ?? 0} logged`);
      return;
    }

    if (normalized === '/clean') {
      addActivity('> /clean');
      pushToast('info', 'Run `peach clean --older-than <days>` from a shell to preview old logs.');
      return;
    }

    if (normalized === '/stats') {
      addActivity('> /stats');
      const message = `Session ${currentSessionId ?? 'none'} ${icons.bullet} ${sessionStats.interventions} interventions ${icons.bullet} ~${sessionStats.tokensSaved} tokens saved`;
      addActivity(message);
      pushToast('info', message);
      return;
    }

    if (normalized === '/hooks') {
      addActivity('> /hooks');
      const message = isConnected
        ? `PostToolUse active for Bash, Read, Grep${projectPath ? ` ${icons.bullet} ${projectPath}` : ''}`
        : 'PostToolUse is not connected. Run /connect after initializing Claude Code.';
      addActivity(message);
      pushToast(isConnected ? 'success' : 'warning', message);
      return;
    }

    if (normalized.startsWith('/')) {
      const error = formatError(`Unknown command: ${normalized}`, 'Try /connect, /disconnect, /status, /sessions, /clean, /stats, /hooks, or /clear.');
      addActivity(error);
      pushToast('error', error);
      return;
    }

    addActivity(`Prompt received: ${input.trim()}`);
  }, [addActivity, currentSessionId, history, isConnected, projectPath, pushToast, refresh, sessionStats]);

  useInput((input, key) => {
    // useApp().exit() unmounts the Ink tree, which restores the terminal
    // (cursor visible, raw mode off) — never process.exit() from the TUI.
    if ((key.ctrl && input === 'c') || (key.ctrl && input === 'd')) {
      exit();
    }

    if (key.ctrl && input === 'r') {
      refresh();
      addActivity('Workspace status refreshed.');
      pushToast('info', 'Workspace status refreshed.');
    }

    if (key.tab) {
      cycleTab(key.shift ? -1 : 1);
    }
  }, { isActive: isRawModeSupported === true });

  return (
    <Box
      flexDirection="column"
      height="100%"
      width="100%"
      justifyContent="space-between"
      paddingY={1}
    >
      <Box flexDirection="column">
        <TabBar active={tab} />
        <TabContent tab={tab} report={history} loading={loading} reveal={reveal} />
      </Box>

      <Box flexDirection="column">
        <ActivityFeed items={activity} />
        <WorkspaceContextDisplay />
        <Toasts toasts={toasts} onDismiss={dismissToast} />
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
