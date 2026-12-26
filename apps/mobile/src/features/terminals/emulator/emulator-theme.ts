import { tamaguiConfig, terminalColors, type ThemeName } from '@tsynapse/ui';
import type { ITheme } from '@xterm/xterm';

export function emulatorTheme(name: ThemeName): ITheme {
  const { background, color, borderStrong, control, accentBorder, textFaint } =
    tamaguiConfig.themes[name];
  return {
    ...terminalColors[name],
    foreground: color.val,
    cursor: color.val,
    cursorAccent: background.val,
    selectionBackground: accentBorder.val,
    selectionInactiveBackground: control.val,
    scrollbarSliderBackground: borderStrong.val,
    scrollbarSliderHoverBackground: textFaint.val,
    scrollbarSliderActiveBackground: textFaint.val,
    background: background.val,
    overviewRulerBorder: background.val,
  };
}
