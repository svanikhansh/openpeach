import React from 'react';
import { Box, Text, useStdout } from 'ink';
import { gradients, palette } from '../brand.js';

const WORDMARK = 'OpenPeach';
const TAGLINE = 'Token-aware Claude Code hooks';

// reveal is 0..1 progress of the left-to-right startup sweep. null (or >= 1)
// renders the wordmark in full — used by tests and after the animation ends.
function revealText(text: string, reveal: number | null): string {
  if (reveal === null || reveal >= 1) return text;
  return text.slice(0, Math.floor(reveal * text.length));
}

export function Banner({ reveal = null }: { reveal?: number | null }) {
  const { stdout } = useStdout();
  const width = stdout.columns || 80;
  const compact = width < 80;

  const label = revealText(WORDMARK, reveal);

  return (
    <Box flexDirection="column" width="100%">
      <Box justifyContent="space-between">
        <Text color={palette.accent}>┌  Welcome to OpenPeach</Text>
        <Text color={palette.accent}>┐</Text>
      </Box>
      <Box flexDirection="column" paddingLeft={compact ? 1 : 2}>
        <Text bold>{gradients.primary(label)}</Text>
        <Text color={palette.muted}>{TAGLINE}</Text>
      </Box>
      <Box justifyContent="space-between">
        <Text color={palette.accent}>└</Text>
        <Text color={palette.muted}>CLI Version 0.2.0  </Text>
      </Box>
    </Box>
  );
}
