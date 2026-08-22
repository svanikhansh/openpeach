import React from 'react';
import { Box, Text } from 'ink';
import { icons, palette, spacing } from '../brand.js';

export const QUICK_COMMANDS = ['/connect', '/disconnect', '/status', '/sessions', '/clean', '/stats', '/hooks', '/clear'];

// Prefix match on the typed slash-command (e.g. "/st" matches /status, /stats).
export function filterCommands(query: string): string[] {
  return QUICK_COMMANDS.filter((command) => command.startsWith(query));
}

export function CommandPalette({ query, selectedIndex }: { query: string; selectedIndex: number }) {
  const filtered = filterCommands(query);
  if (filtered.length === 0) return null;

  return (
    <Box flexDirection="column" marginTop={1} marginBottom={1}>
      {filtered.map((command, index) => (
        <Text key={command} color={index === selectedIndex ? palette.primary : palette.muted}>
          {index === selectedIndex ? `${icons.arrow} ${command}` : `${spacing.indent}${command}`}
        </Text>
      ))}
    </Box>
  );
}
