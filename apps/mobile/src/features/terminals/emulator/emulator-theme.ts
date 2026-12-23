import { palette, tamaguiConfig, type ThemeName } from '@tsynapse/ui';
import type { ITheme } from '@xterm/xterm';

const { gray, red, green, yellow, blue, violet, cyan, brand } = palette;

const light: ITheme = {
  foreground: gray[12],
  cursor: gray[12],
  cursorAccent: gray[1],
  selectionBackground: brand[4],
  selectionInactiveBackground: gray[5],
  scrollbarSliderBackground: `${gray[8]}66`,
  scrollbarSliderHoverBackground: `${gray[8]}99`,
  scrollbarSliderActiveBackground: gray[8],
  black: gray[12],
  red: red[9],
  green: green[10],
  yellow: yellow[9],
  blue: blue[8],
  magenta: violet[8],
  cyan: cyan[9],
  white: gray[6],
  brightBlack: gray[8],
  brightRed: red[8],
  brightGreen: green[9],
  brightYellow: yellow[8],
  brightBlue: blue[7],
  brightMagenta: violet[7],
  brightCyan: cyan[8],
  brightWhite: gray[2],
};

const dark: ITheme = {
  foreground: gray[4],
  cursor: gray[1],
  cursorAccent: gray[12],
  selectionBackground: brand[9],
  selectionInactiveBackground: gray[9],
  scrollbarSliderBackground: `${gray[7]}55`,
  scrollbarSliderHoverBackground: `${gray[7]}99`,
  scrollbarSliderActiveBackground: gray[7],
  black: gray[10],
  red: red[7],
  green: green[8],
  yellow: yellow[7],
  blue: blue[6],
  magenta: violet[5],
  cyan: cyan[7],
  white: gray[5],
  brightBlack: gray[8],
  brightRed: red[6],
  brightGreen: green[6],
  brightYellow: yellow[6],
  brightBlue: blue[5],
  brightMagenta: violet[4],
  brightCyan: cyan[6],
  brightWhite: gray[1],
};

export function emulatorTheme(name: ThemeName): ITheme {
  const { background } = tamaguiConfig.themes[name];
  return {
    ...(name === 'dark' ? dark : light),
    background: background.val,
    overviewRulerBorder: background.val,
  };
}
