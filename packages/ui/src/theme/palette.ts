export const neutrals = {
  light: {
    page: '#f4f5f9',
    aside: '#f4f5f9',
    surface: '#ffffff',
    surfaceHover: '#f7f8fc',
    surfacePress: '#eceef5',
    raised: '#ffffff',
    field: '#eceef5',
    inset: '#eceef5',
    wash: 'rgba(20, 21, 27, 0.04)',
    washStrong: 'rgba(20, 21, 27, 0.07)',
    control: '#e6e8f1',
    controlHover: '#dcdfeb',
    controlPress: '#d0d4e3',
    line: '#e0e3ec',
    lineButton: '#cbd0dd',
    lineStrong: '#848a9e',
    text: '#14151b',
    textMuted: '#545869',
    textFaint: '#646879',
    textQuiet: '#646879',
    veil: 'rgba(0, 0, 0, 0.5)',
  },
  dark: {
    page: '#0e0f13',
    aside: '#13141a',
    surface: '#181a20',
    surfaceHover: '#1e2028',
    surfacePress: '#262933',
    raised: '#1f2129',
    field: '#24262f',
    inset: '#13141a',
    wash: 'rgba(255, 255, 255, 0.04)',
    washStrong: 'rgba(255, 255, 255, 0.07)',
    control: '#2b2e38',
    controlHover: '#343844',
    controlPress: '#3e4250',
    line: '#2a2d37',
    lineButton: '#383c49',
    lineStrong: '#6d7285',
    text: '#f2f3f8',
    textMuted: '#b0b4c4',
    textFaint: '#9a9fb1',
    textQuiet: '#8a8fa1',
    veil: 'rgba(0, 0, 0, 0.5)',
  },
} as const;

export const tones = {
  light: {
    info: { solid: '#0b6bcb', text: '#0a5cad', surface: '#e3f0fd', border: '#a9d0f7' },
    success: { solid: '#1a7f45', text: '#156a39', surface: '#e0f5e8', border: '#9fdab5' },
    warning: { solid: '#a35a00', text: '#8a4b00', surface: '#fdf0dc', border: '#f0c88a' },
    danger: { solid: '#c5372c', text: '#ab2b20', surface: '#fdebe9', border: '#f3b8b1' },
    violet: { solid: '#7a45d1', text: '#6735b8', surface: '#f1eafd', border: '#d0b8f5' },
    cyan: { solid: '#0b7a8c', text: '#096577', surface: '#dff5f8', border: '#97d8e2' },
  },
  dark: {
    info: { solid: '#1b70cd', text: '#86c0fb', surface: '#132a43', border: '#27537f' },
    success: { solid: '#1f8049', text: '#74d69a', surface: '#14301f', border: '#2a6040' },
    warning: { solid: '#a15c08', text: '#f6bb6b', surface: '#37260f', border: '#6f4c1b' },
    danger: { solid: '#c9433a', text: '#ff9f94', surface: '#3a1b17', border: '#743329' },
    violet: { solid: '#8453d6', text: '#c8a8ff', surface: '#2b1f45', border: '#553c86' },
    cyan: { solid: '#0f7888', text: '#6fd3e2', surface: '#0f2f35', border: '#235d68' },
  },
} as const;

type Accent = {
  readonly solid: States;
  readonly on: string;
  readonly text: string;
  readonly surface: States;
  readonly border: string;
};

type States = readonly [atRest: string, hover: string, press: string];

export const accents = {
  light: {
    indigo: {
      solid: ['#4a58de', '#3f4cc8', '#3541b0'],
      on: '#ffffff',
      text: '#3e4bc9',
      surface: ['#e9ebff', '#dfe2ff', '#d5d9ff'],
      border: '#b9c0ff',
    },
    blue: {
      solid: ['#1563dd', '#0055ce', '#014ab4'],
      on: '#ffffff',
      text: '#0052c6',
      surface: ['#e3eeff', '#d7e7ff', '#cddffd'],
      border: '#a5c7ff',
    },
    teal: {
      solid: ['#007773', '#006965', '#005b57'],
      on: '#ffffff',
      text: '#006b66',
      surface: ['#e0f1ef', '#d6ebe9', '#cbe4e2'],
      border: '#9ed2cd',
    },
    green: {
      solid: ['#5d7e00', '#527000', '#476200'],
      on: '#ffffff',
      text: '#4f6c00',
      surface: ['#e9f0df', '#e0ead4', '#d8e3c9'],
      border: '#bacf9c',
    },
    orange: {
      solid: ['#c45000', '#b04700', '#9c3e00'],
      on: '#ffffff',
      text: '#a24100',
      surface: ['#fee5da', '#fcdccf', '#f8d3c3'],
      border: '#fab393',
    },
    pink: {
      solid: ['#c32776', '#b40f69', '#9e0f5b'],
      on: '#ffffff',
      text: '#a70160',
      surface: ['#ffe5ed', '#fcdce6', '#f8d2df'],
      border: '#f6aec8',
    },
    violet: {
      solid: ['#8f42d1', '#8133c1', '#712da9'],
      on: '#ffffff',
      text: '#782bb5',
      surface: ['#f2e8fe', '#ebdffb', '#e5d7f8'],
      border: '#d4b7f7',
    },
    graphite: {
      solid: ['#3d3f49', '#30323c', '#24262f'],
      on: '#ffffff',
      text: '#383a44',
      surface: ['#e1e1e3', '#d9dadc', '#d2d2d5'],
      border: '#a3a4aa',
    },
  },
  dark: {
    indigo: {
      solid: ['#5865ea', '#4e5add', '#444fc7'],
      on: '#ffffff',
      text: '#a5afff',
      surface: ['#23264a', '#292d57', '#2f3464'],
      border: '#454d9c',
    },
    blue: {
      solid: ['#206ce7', '#1261db', '#1559c4'],
      on: '#ffffff',
      text: '#92bcff',
      surface: ['#172a48', '#172e56', '#163464'],
      border: '#2a549b',
    },
    teal: {
      solid: ['#00807b', '#007571', '#006a66'],
      on: '#ffffff',
      text: '#85c9c4',
      surface: ['#10302e', '#0b3735', '#023e3c'],
      border: '#0d6460',
    },
    green: {
      solid: ['#5d7e00', '#547300', '#4c6800'],
      on: '#ffffff',
      text: '#b2cc8b',
      surface: ['#242e12', '#28350f', '#2c3c0a'],
      border: '#496019',
    },
    orange: {
      solid: ['#c45000', '#b54900', '#a54200'],
      on: '#ffffff',
      text: '#f49b72',
      surface: ['#441e0b', '#501f05', '#5b2000'],
      border: '#8f3800',
    },
    pink: {
      solid: ['#cd337e', '#c12474', '#ae2669'],
      on: '#ffffff',
      text: '#f59bbd',
      surface: ['#411c2b', '#4d1c31', '#581c37'],
      border: '#8a3359',
    },
    violet: {
      solid: ['#974cda', '#8d40ce', '#7f3dba'],
      on: '#ffffff',
      text: '#cda6f9',
      surface: ['#322144', '#392350', '#41255d'],
      border: '#683f90',
    },
    graphite: {
      solid: ['#d4d7e4', '#c8cbd8', '#bec0cc'],
      on: '#14151b',
      text: '#dcdee5',
      surface: ['#37383b', '#3c3d41', '#424348'],
      border: '#6f7178',
    },
  },
} as const satisfies Record<ThemeName, Record<string, Accent>>;

export const series = {
  light: ['#d95f1e', '#00977c', '#b07a00', '#d04f8f'],
  dark: ['#e76624', '#00a888', '#d28e05', '#e24d8b'],
} as const;

const indigoLines = { light: '#4a58de', dark: '#7a87ff' } as const;

export const firstSeries = {
  indigo: indigoLines,
  blue: { light: '#1563dd', dark: '#5192ff' },
  teal: indigoLines,
  green: { light: '#5d7e00', dark: '#80a43a' },
  orange: indigoLines,
  pink: indigoLines,
  violet: { light: '#8f42d1', dark: '#b46bfa' },
  graphite: { light: '#3d3f49', dark: '#b0b4c4' },
} as const satisfies Record<ColorName, Record<ThemeName, string>>;

export const white = '#ffffff';
export const black = '#000000';

export type ThemeName = keyof typeof neutrals;
export type ColorName = keyof typeof accents.light;
export type Tone = keyof typeof tones.light | 'accent';
