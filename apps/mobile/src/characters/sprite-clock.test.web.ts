import { awayAfter } from '@/reading/signs-of-somebody';

import { play } from './sprite-clock';
import { beat } from './sprite-sheet';

const late = 2;
let stops: (() => void)[] = [];

beforeEach(() => jest.useFakeTimers({ now: 0 }));
afterEach(() => {
  for (const stop of stops) stop();
  stops = [];
  jest.useRealTimers();
});

function shownBy(cells: readonly number[], phase = 0): readonly number[] {
  const shown: number[] = [];
  stops.push(play({ cells, phase, show: (cell) => shown.push(cell) }));
  return shown;
}

function hide(hidden: boolean) {
  Object.defineProperty(document, 'hidden', { configurable: true, value: hidden });
  document.dispatchEvent(new Event('visibilitychange'));
}

test('it wakes only when another cell comes, with one timer for all', () => {
  const first = shownBy([0, 0, 0, 1]);
  expect(first).toEqual([0]);
  jest.advanceTimersByTime(2 * beat);
  expect(first).toEqual([0]);
  jest.advanceTimersByTime(beat + late);
  expect(first).toEqual([0, 1]);
  shownBy([4, 5, 6, 7]);
  expect(jest.getTimerCount()).toBe(1);
});

test('nothing runs while the page is hidden, or when no picture is left', () => {
  const shown = shownBy([4, 5]);
  hide(true);
  expect(jest.getTimerCount()).toBe(0);
  hide(false);
  jest.advanceTimersByTime(beat + late);
  expect(shown.at(-1)).toBe(5);
  stops.pop()?.();
  expect(jest.getTimerCount()).toBe(0);
});

test('a picture that never changes needs no timer', () => {
  shownBy([3, 3]);
  expect(jest.getTimerCount()).toBe(0);
});

test('a picture rests while nobody is there, and moves again with the first sign', () => {
  const shown = shownBy([4, 5]);
  jest.advanceTimersByTime(awayAfter - beat);
  window.dispatchEvent(new Event('pointermove'));
  jest.advanceTimersByTime(awayAfter - beat);
  expect(jest.getTimerCount()).toBe(1);
  jest.advanceTimersByTime(2 * beat);
  expect(shown.at(-1)).toBe(4);
  expect(jest.getTimerCount()).toBe(0);
  const before = shown.length;
  window.dispatchEvent(new Event('keydown'));
  jest.advanceTimersByTime(2 * (beat + late));
  expect(shown.slice(before)).toContain(5);
});
