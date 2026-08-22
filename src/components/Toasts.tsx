import React, { useEffect } from 'react';
import { Box, Text } from 'ink';
import { icons, palette } from '../brand.js';

export type ToastKind = 'success' | 'info' | 'warning' | 'error';

export interface ToastItem {
  id: number;
  kind: ToastKind;
  message: string;
}

const TOAST_COLORS: Record<ToastKind, string> = {
  success: palette.success,
  info: palette.primary,
  warning: palette.warning,
  error: palette.error,
};

const TOAST_ICONS: Record<ToastKind, string> = {
  success: icons.success,
  info: icons.bullet,
  warning: icons.warning,
  error: icons.failure,
};

const TOAST_DURATION_MS = 2000;

function Toast({ toast, onDismiss }: { toast: ToastItem; onDismiss: (id: number) => void }) {
  useEffect(() => {
    const timer = setTimeout(() => onDismiss(toast.id), TOAST_DURATION_MS);
    return () => clearTimeout(timer);
  }, [toast.id, onDismiss]);

  return (
    <Text color={TOAST_COLORS[toast.kind]}>
      {TOAST_ICONS[toast.kind]} {toast.message}
    </Text>
  );
}

export function Toasts({ toasts, onDismiss }: { toasts: ToastItem[]; onDismiss: (id: number) => void }) {
  if (toasts.length === 0) return null;

  return (
    <Box flexDirection="column" marginTop={1}>
      {toasts.map((toast) => (
        <Toast key={toast.id} toast={toast} onDismiss={onDismiss} />
      ))}
    </Box>
  );
}
