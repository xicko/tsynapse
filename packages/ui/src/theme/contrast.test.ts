import { contrast, mix, toRgb } from '../testing/contrast';
import { faded } from './faded';
import { neutrals, series, tones, type Tone } from './palette';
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

  test.each(['accent', 'danger', 'selected', 'neutral', 'Input'] as const)(
    'has a readable label on %s, also while it is pressed',
    (part) => {
      const { color, background, backgroundHover, backgroundPress } = themes[`${name}_${part}`];
      for (const ground of [background, backgroundHover, backgroundPress]) {
        expect(between(color, ground)).toBeGreaterThanOrEqual(readable);
      }
    },
  );

  test('keeps everything in a row readable while its details are shown', () => {
    const ground = tones[name].accent.surface;
    const texts = [theme.color, theme.textMuted, tones[name].danger.text, tones[name].success.text];
    for (const color of texts) expect(between(color, ground)).toBeGreaterThanOrEqual(readable);
  });

  test('shows the edge of a switch and of the keyboard focus', () => {
    for (const ground of [page, surface, raised]) {
      expect(between(theme.borderStrong, ground)).toBeGreaterThanOrEqual(visible);
      expect(between(theme.outlineColor, ground)).toBeGreaterThanOrEqual(visible);
    }
  });

  test('shows the edge of a field and of what is chosen, also under a pointer', () => {
    for (const part of [themes[`${name}_Input`], themes[`${name}_selected`]]) {
      for (const edge of [part.borderColor, part.borderColorHover, part.borderColorPress]) {
        for (const ground of [page, surface, raised]) {
          expect(between(edge, ground)).toBeGreaterThanOrEqual(visible);
        }
      }
    }
  });

  test('shows the edge of a button without a fill, but quieter than that of a switch', () => {
    for (const ground of [page, surface, raised]) {
      expect(between(theme.borderButton, ground)).toBeGreaterThanOrEqual(1.4);
      expect(between(theme.borderButton, ground)).toBeLessThan(visible);
    }
  });

  test('keeps the text of what is over readable', () => {
    for (const ground of [page, surface, raised]) {
      const text = mix(toRgb(theme.color), toRgb(ground), faded.past);
      expect(contrast(text, toRgb(ground))).toBeGreaterThanOrEqual(readable);
    }
  });

  test('shows every line of a chart', () => {
    for (const color of series[name]) {
      for (const ground of [page, surface, raised]) {
        expect(between(color, ground)).toBeGreaterThanOrEqual(visible);
      }
    }
  });

  test('gives placeholders enough contrast', () => {
    const input = themes[`${name}_Input`];
    expect(between(input.placeholderColor, input.background)).toBeGreaterThanOrEqual(readable);
  });
});
