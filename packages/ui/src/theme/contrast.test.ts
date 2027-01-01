import { apart } from '../testing/apart';
import { contrast, mix, toRgb } from '../testing/contrast';
import { faded } from './faded';
import { accents, neutrals, series, tones, type ColorName } from './palette';
import { themes, themesIn } from './themes';

const readable = 4.5;
const visible = 3;
const names = ['light', 'dark'] as const;
const colors = Object.keys(accents.light) as ColorName[];
const states = Object.keys(tones.light) as (keyof typeof tones.light)[];

const between = (one: string, other: string) => contrast(toRgb(one), toRgb(other));
const distance = (one: string, other: string) => apart(toRgb(one), toRgb(other));

function tintOf(color: string) {
  const opacity = Number(/([\d.]+)\)$/.exec(color)?.[1]);
  return [toRgb(color), opacity] as const;
}

describe.each(names)('the %s theme', (name) => {
  const theme = themes[name];
  const { page, aside, surface, surfaceHover, surfacePress, raised, field, control } =
    neutrals[name];
  const grounds = { page, aside, surface, surfaceHover, surfacePress, raised, field, control };

  test.each(Object.entries(grounds))('has readable text on %s', (_, ground) => {
    for (const color of [theme.color, theme.textMuted, theme.textFaint]) {
      expect(between(color, ground)).toBeGreaterThanOrEqual(readable);
    }
  });

  test('has readable quiet words where nothing is filled', () => {
    for (const ground of [page, surface, raised, neutrals[name].inset]) {
      expect(between(theme.textQuiet, ground)).toBeGreaterThanOrEqual(readable);
    }
  });

  test('has readable words on a quiet button, also while it is touched', () => {
    const { wash, washStrong, color, successText, dangerText } = theme;
    for (const ground of [page, surface, raised, neutrals[name].inset]) {
      for (const [tint, opacity] of [wash, washStrong].map(tintOf)) {
        const touched = mix(tint, toRgb(ground), opacity);
        for (const words of [color, successText, dangerText]) {
          expect(contrast(toRgb(words), touched)).toBeGreaterThanOrEqual(readable);
        }
      }
    }
  });

  test.each(states)('has a readable %s', (tone) => {
    const { solid, text, surface: own } = tones[name][tone];
    for (const ground of [page, surface, raised, field, own]) {
      expect(between(text, ground)).toBeGreaterThanOrEqual(readable);
    }
    for (const ground of [page, surface, raised]) {
      expect(between(solid, ground)).toBeGreaterThanOrEqual(visible);
    }
  });

  test.each(['danger', 'neutral', 'Input'] as const)(
    'has a readable label on %s, also while it is pressed',
    (part) => {
      const { color, background, backgroundHover, backgroundPress } = themes[`${name}_${part}`];
      for (const ground of [background, backgroundHover, backgroundPress]) {
        expect(between(color, ground)).toBeGreaterThanOrEqual(readable);
      }
    },
  );

  test('shows the edge of a switch', () => {
    for (const ground of [page, surface, raised]) {
      expect(between(theme.borderStrong, ground)).toBeGreaterThanOrEqual(visible);
    }
  });

  test('shows the edge of a field, also under a pointer', () => {
    const { borderColor, borderColorHover, borderColorPress } = themes[`${name}_Input`];
    for (const edge of [borderColor, borderColorHover, borderColorPress]) {
      for (const ground of [page, surface, raised]) {
        expect(between(edge, ground)).toBeGreaterThanOrEqual(visible);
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

  test('gives placeholders enough contrast', () => {
    const input = themes[`${name}_Input`];
    expect(between(input.placeholderColor, input.background)).toBeGreaterThanOrEqual(readable);
  });

  describe.each(colors)('in %s', (color) => {
    const all = themesIn(color);
    const own = all[name];

    test.each(['accent', 'selected'] as const)(
      'has a readable label on what is %s, also while it is pressed',
      (part) => {
        const { background, backgroundHover, backgroundPress, ...rest } = all[`${name}_${part}`];
        for (const ground of [background, backgroundHover, backgroundPress]) {
          expect(between(rest.color, ground)).toBeGreaterThanOrEqual(readable);
        }
      },
    );

    test('has readable words in the color, and marks on it', () => {
      for (const ground of [page, surface, raised, field, own.accentSurface]) {
        expect(between(own.accentText, ground)).toBeGreaterThanOrEqual(readable);
      }
      expect(between(own.onAccent, own.accent)).toBeGreaterThanOrEqual(readable);
      for (const ground of [page, surface, raised]) {
        expect(between(own.accent, ground)).toBeGreaterThanOrEqual(visible);
        expect(between(own.outlineColor, ground)).toBeGreaterThanOrEqual(visible);
      }
    });

    test('keeps everything in a row readable while its details are shown', () => {
      const texts = [own.color, own.textMuted, own.dangerText, own.successText];
      for (const text of texts) {
        expect(between(text, own.accentSurface)).toBeGreaterThanOrEqual(readable);
      }
    });

    test('shows the edge of what is chosen, also under a pointer', () => {
      const { borderColor, borderColorHover, borderColorPress } = all[`${name}_selected`];
      for (const edge of [borderColor, borderColorHover, borderColorPress]) {
        for (const ground of [page, surface, raised]) {
          expect(between(edge, ground)).toBeGreaterThanOrEqual(visible);
        }
      }
    });

    test('looks like no state: not all well, not careful, not failed', () => {
      for (const state of ['success', 'warning', 'danger'] as const) {
        const { solid, text } = tones[name][state];
        expect(distance(own.accent, solid)).toBeGreaterThan(0.045);
        expect(distance(own.accentText, text)).toBeGreaterThan(0.045);
      }
    });

    test('shows a switch that is on in another tone than one that is off', () => {
      expect(distance(own.accent, own.borderStrong)).toBeGreaterThan(0.08);
    });

    test('shows every line of a chart, and keeps them apart', () => {
      const others = series[name];
      const closest = Math.min(
        ...others.flatMap((one, index) =>
          others.slice(index + 1).map((other) => distance(one, other)),
        ),
      );
      for (const line of [own.series1, ...others]) {
        for (const ground of [page, surface, raised]) {
          expect(between(line, ground)).toBeGreaterThanOrEqual(visible);
        }
      }
      for (const other of others) {
        expect(distance(own.series1, other)).toBeGreaterThan(closest);
      }
    });
  });
});
