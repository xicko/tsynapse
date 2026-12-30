import {
  accents,
  firstSeries,
  neutrals,
  series,
  tones,
  white,
  type ColorName,
  type ThemeName,
  type Tone,
} from './palette';

type ToneTokens = Record<Tone | `${Tone}${'Text' | 'Surface' | 'Border'}`, string>;

const toneNames = Object.keys(tones.light) as (keyof typeof tones.light)[];

function toneTokens(name: ThemeName, color: ColorName): ToneTokens {
  const accent = accents[name][color];
  const all = [
    ['accent', { ...accent, solid: accent.solid[0], surface: accent.surface[0] }] as const,
    ...toneNames.map((tone) => [tone, tones[name][tone]] as const),
  ];
  const entries = all.flatMap(([tone, { solid, text, surface, border }]) => [
    [tone, solid],
    [`${tone}Text`, text],
    [`${tone}Surface`, surface],
    [`${tone}Border`, border],
  ]);
  return Object.fromEntries(entries) as ToneTokens;
}

function same<Name extends string>(name: Name, color: string) {
  return {
    [name]: color,
    [`${name}Hover`]: color,
    [`${name}Press`]: color,
    [`${name}Focus`]: color,
  } as Record<Name | `${Name}${'Hover' | 'Press' | 'Focus'}`, string>;
}

function baseTheme(name: ThemeName, color: ColorName) {
  const [series2, series3, series4, series5] = series[name];
  const { page, surfaceHover, surfacePress, line, lineButton, lineStrong, text, ...rest } =
    neutrals[name];
  const accent = accents[name][color];
  return {
    background: page,
    backgroundHover: surfaceHover,
    backgroundPress: surfacePress,
    backgroundFocus: surfaceHover,
    surface: rest.surface,
    surfaceHover,
    surfacePress,
    raised: rest.raised,
    field: rest.field,
    inset: rest.inset,
    wash: rest.wash,
    washStrong: rest.washStrong,
    control: rest.control,
    controlHover: rest.controlHover,
    controlPress: rest.controlPress,
    ...same('color', text),
    textMuted: rest.textMuted,
    textFaint: rest.textFaint,
    textQuiet: rest.textQuiet,
    onAccent: accent.on,
    aside: rest.aside,
    veil: rest.veil,
    placeholderColor: rest.textFaint,
    ...same('borderColor', line),
    borderColorFocus: accent.solid[0],
    borderButton: lineButton,
    borderCard: line,
    borderStrong: lineStrong,
    outlineColor: accent.text,
    ...toneTokens(name, color),
    series1: firstSeries[color][name],
    series2,
    series3,
    series4,
    series5,
  };
}

type Base = ReturnType<typeof baseTheme>;

function neutralTheme(base: Base, name: ThemeName) {
  const { control, controlHover, controlPress, text } = neutrals[name];
  return {
    ...base,
    background: control,
    backgroundHover: controlHover,
    backgroundPress: controlPress,
    backgroundFocus: controlHover,
    ...same('color', text),
    ...same('borderColor', 'transparent'),
  };
}

const paper = {
  light: { background: '#ffffff', surface: '#f4f5f9', surfaceHover: '#eceef5' },
  dark: {},
} as const satisfies Record<ThemeName, Partial<Record<keyof Base, string>>>;

function fieldTheme(base: Base, name: ThemeName) {
  const { field, lineStrong } = neutrals[name];
  return {
    ...base,
    ...same('background', field),
    ...same('borderColor', lineStrong),
    borderColorFocus: base.borderColorFocus,
  };
}

const dangerStates = {
  light: [tones.light.danger.solid, '#b13025', '#99281e'],
  dark: [tones.dark.danger.solid, '#b53a32', '#9f3129'],
} as const satisfies Record<ThemeName, readonly [atRest: string, hover: string, press: string]>;

type Filled = { readonly ground: readonly [string, string, string]; readonly words: string };

function filledTheme(base: Base, { ground, words }: Filled, edge = 'transparent') {
  const [atRest, hover, press] = ground;
  return {
    ...base,
    background: atRest,
    backgroundHover: hover,
    backgroundPress: press,
    backgroundFocus: hover,
    ...same('color', words),
    ...same('borderColor', edge),
  };
}

function partsOf(name: ThemeName, color: ColorName) {
  const base = baseTheme(name, color);
  const { solid, on, text, surface } = accents[name][color];
  const field = fieldTheme(base, name);
  return {
    base,
    paper: { ...base, ...paper[name] },
    neutral: neutralTheme(base, name),
    field,
    accent: filledTheme(base, { ground: solid, words: on }),
    danger: filledTheme(base, { ground: dangerStates[name], words: white }),
    selected: filledTheme(base, { ground: surface, words: text }, text),
  };
}

export function themesIn(color: ColorName) {
  const light = partsOf('light', color);
  const dark = partsOf('dark', color);
  return {
    light: light.base,
    dark: dark.base,
    light_paper: light.paper,
    dark_paper: dark.paper,
    light_neutral: light.neutral,
    dark_neutral: dark.neutral,
    light_Input: light.field,
    dark_Input: dark.field,
    light_accent: light.accent,
    dark_accent: dark.accent,
    light_danger: light.danger,
    dark_danger: dark.danger,
    light_selected: light.selected,
    dark_selected: dark.selected,
    light_TextArea: light.field,
    dark_TextArea: dark.field,
  };
}

export const usualColor: ColorName = 'indigo';

export const themes = themesIn(usualColor);

export const colorsOf = (name: ThemeName, color: ColorName) =>
  color === usualColor ? themes[name] : baseTheme(name, color);

export function solidOf(name: ThemeName, color: ColorName) {
  const { solid, on } = accents[name][color];
  return { solid: solid[0], on };
}

export type ThemeColors = ReturnType<typeof colorsOf>;

export type { ColorName, ThemeName };
