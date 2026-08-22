import React from 'react';
import { Box, Text, useStdout } from 'ink';
import { palette, theme } from '../theme.js';

const PEACH_SUNSET = [
  palette.accent,
  palette.surface,
  palette.primary,
  palette.pink,
  palette.secondary,
];

const BLOCK_FONT: Record<string, string[]> = {
  O: [
    ' █████ ',
    '██   ██',
    '██   ██',
    '██   ██',
    '██   ██',
    '██   ██',
    ' █████ ',
  ],
  P: [
    '██████ ',
    '██   ██',
    '██████ ',
    '██     ',
    '██     ',
    '██     ',
    '██     ',
  ],
  E: [
    '███████',
    '██     ',
    '██████ ',
    '██     ',
    '██     ',
    '██     ',
    '███████',
  ],
  N: [
    '██   ██',
    '███  ██',
    '████ ██',
    '██ ████',
    '██  ███',
    '██   ██',
    '██   ██',
  ],
  A: [
    '  ███  ',
    ' ██ ██ ',
    '███████',
    '██   ██',
    '██   ██',
    '██   ██',
    '██   ██',
  ],
  C: [
    ' █████ ',
    '██   ██',
    '██     ',
    '██     ',
    '██     ',
    '██   ██',
    ' █████ ',
  ],
  H: [
    '██   ██',
    '██   ██',
    '███████',
    '██   ██',
    '██   ██',
    '██   ██',
    '██   ██',
  ],
};

const LABEL = 'OPENPEACH';

function buildTextRows(): string[] {
  const rows: string[] = [];
  for (let r = 0; r < 7; r++) {
    rows.push([...LABEL].map((char) => BLOCK_FONT[char][r]).join(' '));
  }
  return rows;
}

export function Banner() {
  const { stdout } = useStdout();
  const width = stdout.columns || 80;
  const compact = width < 80;

  if (compact) {
    return (
      <Box flexDirection="column" width="100%">
        <Text color={palette.accent}>┌  {theme.gradient('OPENPEACH')}</Text>
        <Text color={palette.muted}>└  Token-aware Claude Code hooks</Text>
      </Box>
    );
  }

  const textRows = buildTextRows();
  const coloredRows = textRows.map((row) => theme.gradient(row));

  return (
    <Box flexDirection="column" width="100%">
      <Box justifyContent="space-between">
        <Text color={palette.accent}>┌  Welcome to OpenPeach</Text>
        <Text color={palette.accent}>┐</Text>
      </Box>
      <Box flexDirection="column" alignItems="flex-start">
        {coloredRows.map((line, index) => (
          <Text key={index}>{line}</Text>
        ))}
      </Box>
      <Box justifyContent="space-between">
        <Text color={palette.accent}>└</Text>
        <Text color={palette.muted}>CLI Version 0.1.0  </Text>
      </Box>
    </Box>
  );
}
