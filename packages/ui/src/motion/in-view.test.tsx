import { act, renderHook } from '@testing-library/react-native';

import { useInView } from './in-view';
import { createSight, InSight } from './sight';

const at = (top: number) => ({ getBoundingClientRect: () => ({ top, bottom: top + 20 }) });

function watched(top: number) {
  const sight = createSight();
  sight.framedBy(() => ({ getBoundingClientRect: () => ({ top: 100, bottom: 500 }) }));
  const part = { current: at(top) };
  const { result } = renderHook(() => useInView(part, true), {
    wrapper: ({ children }) => <InSight of={sight}>{children}</InSight>,
  });
  const scrollTo = (next: number) => {
    part.current = at(next);
    sight.moved();
    act(() => jest.runAllTimers());
  };
  return { isSeen: () => result.current, scrollTo };
}

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('a part that appears out of view is not seen, before anybody scrolls', () => {
  const { isSeen, scrollTo } = watched(600);
  expect(isSeen()).toBe(false);
  scrollTo(300);
  expect(isSeen()).toBe(true);
});

test('a part that appears in view is seen until it scrolls away', () => {
  const { isSeen, scrollTo } = watched(300);
  expect(isSeen()).toBe(true);
  scrollTo(40);
  expect(isSeen()).toBe(false);
});
