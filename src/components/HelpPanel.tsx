import React from 'react';
import { Box, Text } from 'ink';
import { getHelpLines } from '../commands/help.js';
import { palette, spacing } from '../brand.js';

export function HelpPanel() {
  const lines = getHelpLines();

  return (
    <Box flexDirection="column" marginTop={1}>
      {lines.map((line, index) => {
        const isTitle = index === 0;
        const isSection = !isTitle && line.length > 0 && !line.startsWith(spacing.indent);
        return (
          <Text key={index} color={isTitle ? palette.accent : isSection ? palette.primary : palette.muted}>
            {line}
          </Text>
        );
      })}
    </Box>
  );
}
