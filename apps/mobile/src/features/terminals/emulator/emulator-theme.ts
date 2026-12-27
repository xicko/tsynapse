import { terminalColors, type ThemeColors, type ThemeName } from '@tsynapse/ui';
import type { ITheme } from '@xterm/xterm';

export function emulatorTheme(name: ThemeName, colors: ThemeColors): ITheme {
  const { background, color, borderStrong, control, accentBorder, textFaint } = colors;
  return {
    ...terminalColors[name],
    foreground: color,
    cursor: color,
    cursorAccent: background,
    selectionBackground: accentBorder,
    selectionInactiveBackground: control,
    scrollbarSliderBackground: borderStrong,
    scrollbarSliderHoverBackground: textFaint,
    scrollbarSliderActiveBackground: textFaint,
    background: background,
    overviewRulerBorder: background,
  };
}
