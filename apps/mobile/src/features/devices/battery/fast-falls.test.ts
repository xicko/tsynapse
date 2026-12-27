import type { BatteryMoment } from '@tsynapse/api';

import { levelsOf } from './battery-levels';
import { fastFalls } from './fast-falls';

const start = Date.parse('2026-01-02T00:00:00Z');
const minute = 60_000;

type Told = readonly [minute: number, level: number, charging?: boolean];

const historyOf = (told: readonly Told[]) => ({
  from: new Date(start).toISOString(),
  until: new Date(start + 10_080 * minute).toISOString(),
  items: told.map(([after, level, charging = false]): BatteryMoment => ({
    at: new Date(start + after * minute).toISOString(),
    level,
    charging,
  })),
});

const slowly = (from: number, high: number, count: number): readonly Told[] =>
  Array.from({ length: count }, (_, index) => [from + index * 30, high - index]);

const quickly = (from: number, high: number, count: number): readonly Told[] =>
  Array.from({ length: count }, (_, index) => [from + index * 3, high - index]);

const inMinutes = (history: ReturnType<typeof historyOf>) =>
  fastFalls(history).map(({ from, until, high, low }) => [
    (from - start) / minute,
    (until - start) / minute,
    high,
    low,
  ]);

test('what fell fast is found, without the slow time around it', () => {
  const told = [...slowly(0, 90, 10), ...quickly(300, 80, 31), ...slowly(420, 49, 10)];
  expect(inMinutes(historyOf(told))).toEqual([[300, 390, 80, 50]]);
});

test('a steady battery has no fast fall, however long it lasts', () => {
  expect(inMinutes(historyOf(slowly(0, 100, 90)))).toEqual([]);
});

test('a jump while nobody reported or while it charged is no fall', () => {
  expect(
    inMinutes(
      historyOf([
        [0, 90],
        [600, 30],
        [610, 30, true],
        [620, 10, true],
        [630, 9],
      ]),
    ),
  ).toEqual([]);
});

test('each charge is a line of its own, and the time without a report stays open', () => {
  const { lines } = levelsOf(
    historyOf([
      [0, 50],
      [10, 48],
      [20, 48, true],
      [50, 80, true],
      [60, 80],
      [900, 60, true],
    ]),
    10_080,
  );
  const shown = lines.map(({ points }) =>
    points.map(({ at, value }) => [Math.round((at - start) / minute), value]),
  );
  expect(shown).toEqual([
    [
      [0, 50],
      [10, 48],
      [20, 48],
      [20, undefined],
      [60, 80],
      [900, undefined],
    ],
    [
      [20, 48],
      [50, 80],
      [60, 80],
      [60, undefined],
      [900, 60],
    ],
  ]);
});
