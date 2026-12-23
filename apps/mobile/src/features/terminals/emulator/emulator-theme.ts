import { tamaguiConfig, type ThemeName } from '@tsynapse/ui';
import type { ITheme } from '@xterm/xterm';

const light: ITheme = {
  black: '#14151b',
  red: '#cc3d3d',
  green: '#006623',
  yellow: '#997300',
  blue: '#0066cc',
  magenta: '#4433ff',
  cyan: '#007f99',
  white: '#d4d6e0',
  brightBlack: '#646879',
  brightRed: '#ff4d4d',
  brightGreen: '#009935',
  brightYellow: '#cc9900',
  brightBlue: '#007fff',
  brightMagenta: '#665eff',
  brightCyan: '#00aacc',
  brightWhite: '#f7f8fc',
};

const dark: ITheme = {
  black: '#3e4250',
  red: '#ff6e6e',
  green: '#00cc47',
  yellow: '#f5c300',
  blue: '#3399ff',
  magenta: '#aeabff',
  cyan: '#00ccf5',
  white: '#dfe1ea',
  brightBlack: '#80859a',
  brightRed: '#ff8e8e',
  brightGreen: '#33ff78',
  brightYellow: '#ffd629',
  brightBlue: '#66b2ff',
  brightMagenta: '#cbc7ff',
  brightCyan: '#33d9ff',
  brightWhite: '#ffffff',
};

export function emulatorTheme(name: ThemeName): ITheme {
  const { background, color, borderStrong, control, accentBorder } = tamaguiConfig.themes[name];
  return {
    ...(name === 'dark' ? dark : light),
    foreground: color.val,
    cursor: color.val,
    cursorAccent: background.val,
    selectionBackground: accentBorder.val,
    selectionInactiveBackground: control.val,
    scrollbarSliderBackground: `${borderStrong.val}66`,
    scrollbarSliderHoverBackground: `${borderStrong.val}99`,
    scrollbarSliderActiveBackground: borderStrong.val,
    background: background.val,
    overviewRulerBorder: background.val,
  };
}
