import { defaultConfig } from '@tamagui/config/v4';

import { palette } from './palette';
import { hueScales, textScale } from './scales';

const { gray, brand } = palette;

const light = {
  ...defaultConfig.themes.light,
  background: gray[1],
  backgroundSubtle: gray[2],
  backgroundStrong: gray[3],
  backgroundHover: gray[4],
  backgroundPress: gray[5],
  backgroundFocus: gray[4],
  color: gray[12],
  colorHover: gray[12],
  colorPress: gray[12],
  colorFocus: gray[12],
  borderColor: gray[4],
  borderColorHover: gray[5],
  borderColorFocus: brand[8],
  placeholderColor: gray[8],
  outlineColor: brand[8],
  ...hueScales({ inverted: false }),
  ...textScale({ inverted: false }),
};

const dark = {
  ...defaultConfig.themes.dark,
  background: gray[12],
  backgroundSubtle: gray[11],
  backgroundStrong: gray[10],
  backgroundHover: gray[9],
  backgroundPress: gray[8],
  backgroundFocus: gray[9],
  color: gray[1],
  colorHover: gray[1],
  colorPress: gray[1],
  colorFocus: gray[1],
  borderColor: gray[9],
  borderColorHover: gray[8],
  borderColorFocus: brand[8],
  placeholderColor: gray[4],
  outlineColor: brand[8],
  ...hueScales({ inverted: true }),
  ...textScale({ inverted: true }),
};

const defaultThemes: Readonly<Record<string, typeof defaultConfig.themes.light>> =
  defaultConfig.themes;

function inputTheme(name: 'light_Input' | 'dark_Input', placeholderColor: string) {
  return { ...(defaultThemes[name] ?? defaultConfig.themes.light), placeholderColor };
}

export const themes = {
  ...defaultConfig.themes,
  light,
  dark,
  light_Input: inputTheme('light_Input', gray[9]),
  dark_Input: inputTheme('dark_Input', gray[7]),
};
export type ThemeName = 'light' | 'dark';
