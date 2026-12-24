import { act, renderHook } from '@testing-library/react-native';

import { revealMore, useRevealed } from './use-revealed';

const words = 'The quick brown fox jumps over the lazy dog and goes on for a while. '.repeat(20);

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

function steps(text: string, isOver: boolean): readonly number[] {
  const found = [0];
  for (let shown = 0; shown < text.length;) {
    shown = revealMore({ text, shown, pace: 32, isOver });
    found.push(shown);
  }
  return found;
}

test('a burst is shown in many small steps that end at words', () => {
  const found = steps(words, false);
  expect(found.length).toBeGreaterThan(20);
  expect(found.at(-1)).toBe(words.length);
  for (const at of found.slice(1, -1)) expect(words.charAt(at)).toBe(' ');
});

test('the last part of a finished text comes sooner', () => {
  expect(steps(words, true).length).toBeLessThan(steps(words, false).length);
});

test('a character of two halves is never cut', () => {
  const faces = '😀'.repeat(200);
  for (const at of steps(faces, false)) expect(at % 2).toBe(0);
});

test('what is there at first is shown at once, and what comes later smoothly', () => {
  const { result, rerender } = renderHook(
    ({ text }: { readonly text: string }) => useRevealed(text, false),
    {
      initialProps: { text: 'Hello' },
    },
  );
  expect(result.current).toEqual({ shown: 'Hello', isBehind: false });
  rerender({ text: `Hello ${words}` });
  expect(result.current.isBehind).toBe(true);
  act(() => jest.advanceTimersByTime(100));
  const early = result.current.shown.length;
  expect(early).toBeGreaterThan(100);
  expect(early).toBeLessThan(words.length);
  act(() => jest.advanceTimersByTime(3_000));
  expect(result.current).toEqual({ shown: `Hello ${words}`, isBehind: false });
});

test('pieces that come faster than the pace do not hold the text back', () => {
  const { result, rerender } = renderHook(
    ({ text }: { readonly text: string }) => useRevealed(text, false),
    {
      initialProps: { text: words.repeat(8) },
    },
  );
  let text = words.repeat(8);
  for (let piece = 0; piece < 40; piece += 1) {
    text += 'and more ';
    rerender({ text });
    act(() => jest.advanceTimersByTime(30));
  }
  expect(text.length - result.current.shown.length).toBeLessThan(150);
});

test('a text that became shorter is shown whole', () => {
  const { result, rerender } = renderHook(
    ({ text }: { readonly text: string }) => useRevealed(text, true),
    {
      initialProps: { text: 'Hello there' },
    },
  );
  rerender({ text: 'Hello' });
  expect(result.current).toEqual({ shown: 'Hello', isBehind: false });
});
