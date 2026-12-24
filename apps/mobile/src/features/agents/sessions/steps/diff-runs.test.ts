import { tamaguiConfig } from '@tsynapse/ui';
import { contrast, toRgb, type Rgb } from '@tsynapse/ui/testing';

import { diffRuns, firstRuns } from './diff-runs';

describe('a diff', () => {
  it('becomes runs of the same kind, each line with its sign', () => {
    const diff =
      '@@ -9,3 +10,4 @@ func main()\n a\n-b\n-c\n+d\n\\ No newline at end of file\n@@ @@\n---x\n+++y\n';
    expect(diffRuns(diff).map(({ kind, text }) => [kind, text])).toEqual([
      ['place', 'Line 10'],
      ['same', '  a'],
      ['removed', '− b\n− c'],
      ['added', '+ d'],
      ['note', 'No newline at end of file'],
      ['place', 'Somewhere in the file'],
      ['removed', '− --x'],
      ['added', '+ ++y'],
      ['same', '  '],
    ]);
  });

  it('is drawn in parts', () => {
    const runs = diffRuns(Array.from({ length: 200 }, () => '+a').join('\n'));
    expect(runs.map(({ lines }) => lines)).toEqual([40, 40, 40, 40, 40]);
    expect(firstRuns(runs, 80).shown).toHaveLength(2);
    expect(firstRuns(runs, 80).left).toBe(120);
    expect(firstRuns(runs, 10).shown).toHaveLength(1);
    expect(firstRuns(runs, 500).left).toBe(0);
  });
});

const seenBy = {
  'without red cones': [
    [0.152286, 1.052583, -0.204868],
    [0.114503, 0.786281, 0.099216],
    [-0.003882, -0.048116, 1.051998],
  ],
  'without green cones': [
    [0.367322, 0.860646, -0.227968],
    [0.280085, 0.672501, 0.047413],
    [-0.01182, 0.04294, 0.968881],
  ],
} as const;

function seen(color: Rgb, matrix: (typeof seenBy)[keyof typeof seenBy]): Rgb {
  const linear = color.map((value) => (value / 255) ** 2.2);
  const [red = 0, green = 0, blue = 0] = matrix.map(([r, g, b]) => {
    const value = r * (linear[0] ?? 0) + g * (linear[1] ?? 0) + b * (linear[2] ?? 0);
    return 255 * Math.min(1, Math.max(0, value)) ** (1 / 2.2);
  });
  return [red, green, blue];
}

function distance(first: Rgb, second: Rgb): number {
  return Math.hypot(...first.map((value, index) => value - (second[index] ?? 0)));
}

describe.each(['light', 'dark'] as const)('the colors of a change in the %s theme', (theme) => {
  const { infoSurface, infoText, dangerSurface, dangerText } = tamaguiConfig.themes[theme];
  const pairs = [
    [infoSurface, dangerSurface],
    [infoText, dangerText],
  ] as const;

  it.each(Object.entries(seenBy))('differ for an eye %s', (_, matrix) => {
    for (const [added, removed] of pairs) {
      const [first, second] = [added, removed].map(({ val }) => seen(toRgb(val), matrix));
      expect(distance(first ?? [0, 0, 0], second ?? [0, 0, 0])).toBeGreaterThan(20);
    }
  });

  it('can be read', () => {
    expect(contrast(toRgb(infoText.val), toRgb(infoSurface.val))).toBeGreaterThan(4.5);
    expect(contrast(toRgb(dangerText.val), toRgb(dangerSurface.val))).toBeGreaterThan(4.5);
  });
});
