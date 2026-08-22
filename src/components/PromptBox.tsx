import React, { useState } from 'react';
import { Box, Text, useInput, useStdin } from 'ink';
import TextInput from 'ink-text-input';
import { CommandPalette, filterCommands } from './CommandPalette.js';
import { palette, theme } from '../theme.js';

interface PromptBoxProps {
  onSubmit?: (query: string) => void;
  placeholder?: string;
  maxLength?: number;
}

function InteractivePrompt({ onSubmit, maxLength = 5000 }: { onSubmit?: (query: string) => void; maxLength?: number }) {
  const [query, setQuery] = useState('');
  const [paletteIndex, setPaletteIndex] = useState(0);

  const paletteMode = query.startsWith('/') && query.length > 1;
  const filtered = paletteMode ? filterCommands(query) : [];

  useInput((input, key) => {
    if (paletteMode && filtered.length > 0) {
      if (key.upArrow) {
        setPaletteIndex((index) => Math.max(0, index - 1));
        return;
      }
      if (key.downArrow) {
        setPaletteIndex((index) => Math.min(filtered.length - 1, index + 1));
        return;
      }
    }

    if (key.return && query.trim().length > 0) {
      const selected = paletteMode && filtered.length > 0
        ? filtered[Math.min(paletteIndex, filtered.length - 1)]
        : query.trim();
      onSubmit?.(selected);
      setQuery('');
      setPaletteIndex(0);
    }
  });

  const handleChange = (value: string) => {
    const sanitized = value.replace(/[\x00-\x08\x0B\x0C\x0E-\x1F\x7F]/g, '').slice(0, maxLength);
    setQuery(sanitized);
    setPaletteIndex(0);
  };

  return (
    <Box flexDirection="column">
      {paletteMode && <CommandPalette query={query} selectedIndex={paletteIndex} />}
      <Box>
        <Text color={palette.accent}>{'> '}</Text>
        <TextInput value={query} onChange={handleChange} />
      </Box>
    </Box>
  );
}

export function PromptBox({ onSubmit, placeholder, maxLength = 5000 }: PromptBoxProps) {
  const { isRawModeSupported } = useStdin();

  return (
    <Box
      borderStyle="round"
      borderColor={palette.primary}
      flexDirection="column"
      paddingX={1}
      marginTop={1}
      width="100%"
    >
      <Text color={palette.muted}>
        {placeholder ?? `> Type ${theme.primary('/')} to filter commands ${theme.muted('・')} 1-8 run directly ${theme.muted('・')} @ to mention files`}
      </Text>
      {isRawModeSupported ? (
        <InteractivePrompt onSubmit={onSubmit} maxLength={maxLength} />
      ) : (
        <Text color={palette.muted}>{'> (interactive input requires a TTY)'}</Text>
      )}
    </Box>
  );
}
