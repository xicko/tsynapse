import { act, renderHook } from '@testing-library/react-native';

import { useSettled } from './use-settled';

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('follows the text once typing pauses, and a cleared one at once', () => {
  const { result, rerender } = renderHook(({ text }: { text: string }) => useSettled(text), {
    initialProps: { text: '' },
  });
  rerender({ text: 'tr' });
  act(() => jest.advanceTimersByTime(200));
  rerender({ text: 'train' });
  act(() => jest.advanceTimersByTime(200));
  expect(result.current).toBe('');
  act(() => jest.advanceTimersByTime(100));
  expect(result.current).toBe('train');
  rerender({ text: '' });
  expect(result.current).toBe('');
});
