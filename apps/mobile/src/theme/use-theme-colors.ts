import { colorsOf } from '@tsynapse/ui';

import { useThemeStore } from './theme-store';

export function useThemeColors() {
  const theme = useThemeStore((state) => state.theme);
  const color = useThemeStore((state) => state.color);
  return colorsOf(theme, color);
}
