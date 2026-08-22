import chalk from 'chalk';
import gradient from 'gradient-string';

export const palette = {
  primary: '#FF9671',
  secondary: '#845EC2',
  success: '#58D68D',
  warning: '#F5C451',
  error: '#FF6B6B',
  muted: '#8A8F98',
  accent: '#FFF4E6',
  surface: '#FFE3D1',
  pink: '#FF6F91',
  neutral: '#D5D8DC',
} as const;

export const theme = {
  palette,
  primary: (text: string) => chalk.hex(palette.primary)(text),
  secondary: (text: string) => chalk.hex(palette.secondary)(text),
  success: (text: string) => chalk.hex(palette.success)(text),
  warning: (text: string) => chalk.hex(palette.warning)(text),
  error: (text: string) => chalk.hex(palette.error)(text),
  muted: (text: string) => chalk.hex(palette.muted)(text),
  accent: (text: string) => chalk.hex(palette.accent)(text),
  gradient: (text: string) => gradient([palette.accent, palette.surface, palette.primary, palette.secondary])(text),
};
