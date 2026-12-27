import { act, render, renderHook } from '@testing-library/react-native';

import { PageIsShown } from '@/events/shown-age';

import { timeAgo } from './format-time';
import { useClock, useNow } from './use-now';

const minute = 60_000;

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

const step = 30_000;

function pass(time: number) {
  for (let passed = 0; passed < time; passed += step) {
    act(() => jest.advanceTimersByTime(Math.min(step, time - passed)));
  }
}

function Reads({ hear }: { readonly hear: (now: number) => void }) {
  hear(useNow());
  return null;
}

test('a page that nobody sees stands still, and knows the time when it is shown again', () => {
  const began = Date.now();
  const hear = jest.fn();
  const page = (isShown: boolean) => (
    <PageIsShown value={isShown}>
      <Reads hear={hear} />
    </PageIsShown>
  );
  const { rerender } = render(page(true));
  pass(minute);
  expect(hear).toHaveBeenLastCalledWith(began + minute);
  rerender(page(false));
  hear.mockClear();
  pass(10 * minute);
  expect(hear).not.toHaveBeenCalled();
  expect(jest.getTimerCount()).toBe(0);
  rerender(page(true));
  expect(hear).toHaveBeenLastCalledWith(began + 11 * minute);
});

test('all that asks for the time hears it at the same moment', () => {
  const [first, second] = [jest.fn(), jest.fn()];
  render(<Reads hear={first} />);
  pass(10_000);
  render(<Reads hear={second} />);
  pass(minute);
  expect(first.mock.lastCall).toEqual(second.mock.lastCall);
  expect(jest.getTimerCount()).toBe(1);
});

test('words about a time are drawn again only when they change', () => {
  const at = new Date().toISOString();
  const words: string[] = [];
  renderHook(() => void words.push(useClock((now) => timeAgo(at, now))));
  pass(3 * minute);
  expect(words).toEqual(['just now', '1 min ago', '2 min ago', '3 min ago']);
  pass(58 * minute);
  words.length = 0;
  pass(30 * minute);
  expect(words).toEqual([]);
});
