import React from 'react';
import { Box, Text, useStdout } from 'ink';
import { palette, theme } from '../theme.js';

export function ShortcutBar() {
  const { stdout } = useStdout();
  const compact = (stdout.columns || 80) < 80;
  const rows = compact
    ? [
        `${theme.accent('Ctrl+C')} Exit ・ ${theme.accent('Ctrl+R')} Refresh ・ ${theme.accent('Tab')} Switch tab`,
        `${theme.primary('/disconnect')} ・ ${theme.primary('/status')} ・ ${theme.primary('/sessions')} ・ ${theme.primary('/clean')}`,
      ]
    : [`${theme.accent('Ctrl+C')} Exit ・ ${theme.accent('Ctrl+R')} Refresh ・ ${theme.accent('Tab')} Switch tab ・ ${theme.primary('/disconnect')} ・ ${theme.primary('/status')} ・ ${theme.primary('/sessions')} ・ ${theme.primary('/clean')}`];

  return (
    <Box flexDirection="column" paddingTop={1}>
      {rows.map((row, index) => <Text key={index} color={palette.muted}>{row}</Text>)}
    </Box>
  );
}
