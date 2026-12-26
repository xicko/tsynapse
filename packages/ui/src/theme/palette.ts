export const neutrals = {
  light: {
    page: '#f4f5f9',
    surface: '#ffffff',
    surfaceHover: '#f7f8fc',
    surfacePress: '#eceef5',
    raised: '#ffffff',
    field: '#eceef5',
    control: '#e6e8f1',
    controlHover: '#dcdfeb',
    controlPress: '#d0d4e3',
    line: '#e0e3ec',
    lineButton: '#cbd0dd',
    lineStrong: '#848a9e',
    text: '#14151b',
    textMuted: '#545869',
    textFaint: '#646879',
    veil: 'rgba(0, 0, 0, 0.5)',
  },
  dark: {
    page: '#0e0f13',
    surface: '#181a20',
    surfaceHover: '#1e2028',
    surfacePress: '#262933',
    raised: '#1f2129',
    field: '#24262f',
    control: '#2b2e38',
    controlHover: '#343844',
    controlPress: '#3e4250',
    line: '#2a2d37',
    lineButton: '#383c49',
    lineStrong: '#6d7285',
    text: '#f2f3f8',
    textMuted: '#b0b4c4',
    textFaint: '#9a9fb1',
    veil: 'rgba(0, 0, 0, 0.5)',
  },
} as const;

export const tones = {
  light: {
    accent: { solid: '#4a58de', text: '#3e4bc9', surface: '#e9ebff', border: '#b9c0ff' },
    info: { solid: '#0b6bcb', text: '#0a5cad', surface: '#e3f0fd', border: '#a9d0f7' },
    success: { solid: '#1a7f45', text: '#156a39', surface: '#e0f5e8', border: '#9fdab5' },
    warning: { solid: '#a35a00', text: '#8a4b00', surface: '#fdf0dc', border: '#f0c88a' },
    danger: { solid: '#c5372c', text: '#ab2b20', surface: '#fdebe9', border: '#f3b8b1' },
    violet: { solid: '#7a45d1', text: '#6735b8', surface: '#f1eafd', border: '#d0b8f5' },
    cyan: { solid: '#0b7a8c', text: '#096577', surface: '#dff5f8', border: '#97d8e2' },
  },
  dark: {
    accent: { solid: '#5865ea', text: '#a5afff', surface: '#23264a', border: '#454d9c' },
    info: { solid: '#1b70cd', text: '#86c0fb', surface: '#132a43', border: '#27537f' },
    success: { solid: '#1f8049', text: '#74d69a', surface: '#14301f', border: '#2a6040' },
    warning: { solid: '#a15c08', text: '#f6bb6b', surface: '#37260f', border: '#6f4c1b' },
    danger: { solid: '#c9433a', text: '#ff9f94', surface: '#3a1b17', border: '#743329' },
    violet: { solid: '#8453d6', text: '#c8a8ff', surface: '#2b1f45', border: '#553c86' },
    cyan: { solid: '#0f7888', text: '#6fd3e2', surface: '#0f2f35', border: '#235d68' },
  },
} as const;

export const series = {
  light: ['#4a58de', '#d95f1e', '#00977c', '#b07a00', '#d04f8f'],
  dark: ['#7a87ff', '#e76624', '#00a888', '#d28e05', '#e24d8b'],
} as const;

export const white = '#ffffff';
export const black = '#000000';

export type ThemeName = keyof typeof neutrals;
export type Tone = keyof typeof tones.light;
