import React, { useCallback, useRef, useState } from 'react';
import { Box, Text, useStdin } from 'ink';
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
  // When the palette executes on a digit press, ink-select-input's built-in
  // 1-9 selection fires first and ink-text-input then appends the digit to the
  // query in the same keypress. The guard discards that stray append.
  const executingRef = useRef(false);

  const paletteMode = query.startsWith('/') && query.length > 1;
  const filtered = paletteMode ? filterCommands(query) : [];

  const runCommand = useCallback((command: string) => {
    executingRef.current = true;
    // Reset the guard on the next tick so the *next* genuine keystroke is not
    // swallowed (the stray append from this keypress arrives synchronously).
    setTimeout(() => {
      executingRef.current = false;
    }, 0);
    setQuery('');
    onSubmit?.(command);
  }, [onSubmit]);

  const handleChange = useCallback((value: string) => {
    if (executingRef.current) {
      executingRef.current = false;
      return;
    }
    const sanitized = value.replace(/[\x00-\x08\x0B\x0C\x0E-\x1F\x7F]/g, '').slice(0, maxLength);
    setQuery(sanitized);
  }, [maxLength]);

  const handleSubmit = useCallback((value: string) => {
    const trimmed = value.trim();
    if (trimmed.length === 0) return;
    // ink-text-input's onSubmit fires on Enter *after* ink-select-input's
    // onSelect (handlers run in registration order). When the palette has
    // matches, the selection was already executed and the query cleared, so
    // fall through only for the plain prompt or an unmatched palette query.
    if (paletteMode && filtered.length > 0) return;
    setQuery('');
    onSubmit?.(trimmed);
  }, [onSubmit, paletteMode, filtered.length]);

  return (
    <Box flexDirection="column">
      {paletteMode && <CommandPalette query={query} onSelect={runCommand} />}
      <Box>
        <Text color={palette.accent}>{'> '}</Text>
        {/* ink-text-input is the single text-entry path: it handles character
            input, cursor movement, backspace, and ignores arrows/Ctrl+C/Tab so
            ink-select-input and the app-level shortcuts keep those keys. */}
        <TextInput value={query} onChange={handleChange} onSubmit={handleSubmit} />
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
