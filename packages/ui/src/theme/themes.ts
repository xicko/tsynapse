import { neutrals, series, tones, white, type ThemeName, type Tone } from './palette';

type ToneTokens = Record<Tone | `${Tone}${'Text' | 'Surface' | 'Border'}`, string>;

const toneNames = Object.keys(tones.light) as Tone[];

function toneTokens(name: ThemeName): ToneTokens {
  const entries = toneNames.flatMap((tone) => {
    const { solid, text, surface, border } = tones[name][tone];
    return [
      [tone, solid],
      [`${tone}Text`, text],
      [`${tone}Surface`, surface],
      [`${tone}Border`, border],
    ];
  });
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

function baseTheme(name: ThemeName) {
  const [series1, series2, series3, series4, series5] = series[name];
  const { page, surfaceHover, surfacePress, line, lineButton, lineStrong, text, ...rest } =
    neutrals[name];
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
    control: rest.control,
    controlHover: rest.controlHover,
    controlPress: rest.controlPress,
    ...same('color', text),
    textMuted: rest.textMuted,
    textFaint: rest.textFaint,
    onSolid: white,
    veil: rest.veil,
    placeholderColor: rest.textFaint,
    ...same('borderColor', line),
    borderColorFocus: tones[name].accent.solid,
    borderButton: lineButton,
    borderStrong: lineStrong,
    outlineColor: tones[name].accent.text,
    ...toneTokens(name),
    series1,
    series2,
    series3,
    series4,
    series5,
  };
}

function neutralTheme(name: ThemeName) {
  const { control, controlHover, controlPress, text } = neutrals[name];
  return {
    ...baseTheme(name),
    background: control,
    backgroundHover: controlHover,
    backgroundPress: controlPress,
    backgroundFocus: controlHover,
    ...same('color', text),
    ...same('borderColor', 'transparent'),
  };
}

function fieldTheme(name: ThemeName) {
  const { field, lineStrong } = neutrals[name];
  return {
    ...baseTheme(name),
    ...same('background', field),
    ...same('borderColor', lineStrong),
    borderColorFocus: tones[name].accent.solid,
  };
}

const solidStates = {
  light: { accent: ['#3f4cc8', '#3541b0'], danger: ['#b13025', '#99281e'] },
  dark: { accent: ['#4e5add', '#444fc7'], danger: ['#b53a32', '#9f3129'] },
} as const satisfies Record<ThemeName, Record<string, readonly [hover: string, press: string]>>;

function solidTheme(name: ThemeName, tone: 'accent' | 'danger') {
  const { solid } = tones[name][tone];
  const [hover, press] = solidStates[name][tone];
  return {
    ...baseTheme(name),
    background: solid,
    backgroundHover: hover,
    backgroundPress: press,
    backgroundFocus: hover,
    ...same('color', white),
    ...same('borderColor', 'transparent'),
  };
}

const selectedStates = {
  light: ['#dfe2ff', '#d5d9ff'],
  dark: ['#292d57', '#2f3464'],
} as const satisfies Record<ThemeName, readonly [hover: string, press: string]>;

function selectedTheme(name: ThemeName) {
  const { text, surface } = tones[name].accent;
  const [hover, press] = selectedStates[name];
  return {
    ...baseTheme(name),
    background: surface,
    backgroundHover: hover,
    backgroundPress: press,
    backgroundFocus: hover,
    ...same('color', text),
    ...same('borderColor', text),
  };
}

const parts = {
  light: baseTheme('light'),
  dark: baseTheme('dark'),
  light_neutral: neutralTheme('light'),
  dark_neutral: neutralTheme('dark'),
  light_Input: fieldTheme('light'),
  dark_Input: fieldTheme('dark'),
  light_accent: solidTheme('light', 'accent'),
  dark_accent: solidTheme('dark', 'accent'),
  light_danger: solidTheme('light', 'danger'),
  dark_danger: solidTheme('dark', 'danger'),
  light_selected: selectedTheme('light'),
  dark_selected: selectedTheme('dark'),
};

export const themes = {
  ...parts,
  light_TextArea: parts.light_Input,
  dark_TextArea: parts.dark_Input,
};

export type { ThemeName };
