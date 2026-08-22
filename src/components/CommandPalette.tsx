import React from 'react';
import { Box, Text } from 'ink';
import SelectInput from 'ink-select-input';
import { icons, palette, spacing } from '../brand.js';

export const QUICK_COMMANDS = ['/connect', '/disconnect', '/status', '/sessions', '/clean', '/stats', '/hooks', '/clear'];

// Prefix match on the typed slash-command (e.g. "/st" matches /status, /stats).
export function filterCommands(query: string): string[] {
  return QUICK_COMMANDS.filter((command) => command.startsWith(query));
}

interface PaletteItem {
  label: string;
  value: string;
}

function Indicator({ isSelected = false }: { isSelected?: boolean }) {
  return (
    <Box marginRight={1}>
      <Text color={isSelected ? palette.primary : palette.muted}>
        {isSelected ? icons.arrow : ' '}
      </Text>
    </Box>
  );
}

function Item({ isSelected = false, label }: { isSelected?: boolean; label: string }) {
  return <Text color={isSelected ? palette.accent : palette.muted}>{label}</Text>;
}

export function CommandPalette({ query, onSelect }: { query: string; onSelect: (command: string) => void }) {
  const items: PaletteItem[] = filterCommands(query).map((command) => ({ label: command, value: command }));
  if (items.length === 0) return null;

  // ink-select-input owns navigation (arrow keys with wraparound, Enter to
  // select, and 1-9 fast selection). PromptBox handles the surrounding text
  // input via ink-text-input; nothing here hand-rolls key handling.
  return (
    <Box flexDirection="column" marginTop={1} marginBottom={1}>
      <SelectInput
        items={items}
        indicatorComponent={Indicator}
        itemComponent={Item}
        onSelect={(item) => onSelect(item.value)}
      />
    </Box>
  );
}
