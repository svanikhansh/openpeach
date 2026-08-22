import { brand, formatError, gradients, icons, palette, spacing } from './brand.js';

// Compatibility re-export: brand.ts is the design system, theme.ts keeps
// existing imports working.
export { brand, formatError, gradients, icons, palette, spacing };

// Legacy `theme` object — kept for backwards compatibility. Prefer brand.*
// and icons.* in new code.
export const theme = {
  palette,
  primary: brand.primary,
  secondary: brand.secondary,
  success: brand.success,
  warning: brand.warning,
  error: (text: string) => brand.failure(text),
  muted: brand.muted,
  accent: brand.accent,
  gradient: (text: string) => gradients.primary(text),
};
