import React from 'react';
import { Box, Text, useStdout } from 'ink';
import { gradients, palette } from '../brand.js';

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

// reveal is 0..1 progress of the left-to-right startup sweep. null (or >= 1)
// renders the banner in full — used by tests and after the animation ends.
function revealText(text: string, reveal: number | null): string {
  if (reveal === null || reveal >= 1) return text;
  return text.slice(0, Math.floor(reveal * text.length));
}

export function Banner({ reveal = null }: { reveal?: number | null }) {
  const { stdout } = useStdout();
  const width = stdout.columns || 80;
  const compact = width < 80;

  if (compact) {
    const label = revealText('OPENPEACH', reveal);
    return (
      <Box flexDirection="column" width="100%">
        <Text color={palette.accent}>┌  {gradients.primary(label)}</Text>
        <Text color={palette.muted}>└  Token-aware Claude Code hooks</Text>
      </Box>
    );
  }

  const textRows = buildTextRows();
  const revealedRows = reveal === null || reveal >= 1
    ? textRows
    : textRows.map((row) => row.slice(0, Math.floor(reveal * row.length)));
  const coloredRows = revealedRows.map((row) => gradients.primary(row));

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
        <Text color={palette.muted}>CLI Version 0.2.0  </Text>
      </Box>
    </Box>
  );
}
