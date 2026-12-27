import { act, renderHook } from '@testing-library/react-native';

import { hasFinished, hopOn, useIsGlad } from './gladness';

const atWork = [{ state: 'working' }] as const;

test.each([
  [true, 'has finished its turn', { state: 'idle' }, atWork],
  [false, 'was not at work before', { state: 'idle' }, [{ state: 'idle' }]],
  [false, 'was never seen before', { state: 'idle' }, []],
  [false, 'waits for an answer', { state: 'waiting' }, atWork],
  [false, 'failed', { state: 'failed' }, atWork],
  [false, 'was stopped', { state: 'stopped' }, atWork],
  [false, 'nobody answered', { state: 'idle', unanswered: '2026-01-02T03:04:05Z' }, atWork],
  [false, 'goes on after its limit', { state: 'idle', continues: 'limit' }, atWork],
  [false, 'left something running', { state: 'idle', background: 1 }, atWork],
] as const)('it is %s that the animal hops for an agent that %s', (hops, _, now, before) => {
  expect(hasFinished(now, before)).toBe(hops);
});

test('it hops on its own computer and stops by itself, also when two finish', () => {
  jest.useFakeTimers();
  const tower = renderHook(() => useIsGlad('tower'));
  const attic = renderHook(() => useIsGlad('attic'));
  act(() => hopOn('tower'));
  expect([tower.result.current, attic.result.current]).toEqual([true, false]);
  act(() => jest.advanceTimersByTime(3_000));
  act(() => hopOn('tower'));
  act(() => jest.advanceTimersByTime(3_000));
  expect(tower.result.current).toBe(true);
  act(() => jest.advanceTimersByTime(3_000));
  expect(tower.result.current).toBe(false);
  expect(jest.getTimerCount()).toBe(0);
  jest.useRealTimers();
});
