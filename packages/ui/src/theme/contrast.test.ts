import { contrast, toRgb } from '../testing/contrast';
import { toastColors } from '../toast/toast';
import { neutrals, tones, type Tone } from './palette';
import { themes } from './themes';

const readable = 4.5;
const visible = 3;
const names = ['light', 'dark'] as const;
const allTones = Object.keys(tones.light) as Tone[];

const between = (one: string, other: string) => contrast(toRgb(one), toRgb(other));

describe.each(names)('the %s theme', (name) => {
  const theme = themes[name];
  const { page, surface, surfaceHover, surfacePress, raised, field, control } = neutrals[name];
  const grounds = { page, surface, surfaceHover, surfacePress, raised, field, control };

  test.each(Object.entries(grounds))('has readable text on %s', (_, ground) => {
    for (const color of [theme.color, theme.textMuted, theme.textFaint]) {
      expect(between(color, ground)).toBeGreaterThanOrEqual(readable);
    }
  });

  test.each(allTones)('has a readable %s', (tone) => {
    const { solid, text, surface: own } = tones[name][tone];
    for (const ground of [page, surface, raised, field, own]) {
      expect(between(text, ground)).toBeGreaterThanOrEqual(readable);
    }
    expect(between(theme.onSolid, solid)).toBeGreaterThanOrEqual(readable);
    for (const ground of [page, surface, raised]) {
      expect(between(solid, ground)).toBeGreaterThanOrEqual(visible);
    }
  });

  test.each(['accent', 'danger', 'selected', 'softDanger', 'neutral', 'Input'] as const)(
    'has a readable label on %s, also while it is pressed',
    (part) => {
      const { color, background, backgroundHover, backgroundPress } = themes[`${name}_${part}`];
      for (const ground of [background, backgroundHover, backgroundPress]) {
        expect(between(color, ground)).toBeGreaterThanOrEqual(readable);
      }
    },
  );

  test('shows the edge of a switch and of the keyboard focus', () => {
    for (const ground of [page, surface, raised]) {
      expect(between(theme.borderStrong, ground)).toBeGreaterThanOrEqual(visible);
      expect(between(theme.outlineColor, ground)).toBeGreaterThanOrEqual(visible);
    }
  });

  test('gives placeholders enough contrast', () => {
    const input = themes[`${name}_Input`];
    expect(between(input.placeholderColor, input.background)).toBeGreaterThanOrEqual(readable);
  });
});

test.each(['info', 'error'] as const)('an %s toast is readable', (tone) => {
  const { text, [tone]: background } = toastColors;
  expect(between(text, background)).toBeGreaterThanOrEqual(readable);
});
