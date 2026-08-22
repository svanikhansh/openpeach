import React from 'react';
import { Box, Text, useStdout } from 'ink';
import { palette, theme } from '../theme.js';

const COMMANDS = ['/connect', '/disconnect', '/status', '/sessions', '/clean', '/stats', '/hooks', '/clear'];

export function QuickCommands() {
  const { stdout } = useStdout();
  const compact = (stdout.columns || 80) < 80;
  const commandText = COMMANDS.map((command, index) => `${index + 1} ${theme.primary(command)}`);
  const rows = compact
    ? [commandText.slice(0, 4).join('  '), commandText.slice(4).join('  ')]
    : [commandText.join('  ')];

  return (
    <Box flexDirection="column">
      <Text color={palette.muted}>Quick commands</Text>
      {rows.map((row, index) => <Text key={index} color={palette.accent}>{row}</Text>)}
    </Box>
  );
}
