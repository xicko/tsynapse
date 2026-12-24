import { retryDelay } from './retry-delay';

test('every failure doubles the pause, up to a limit', () => {
  jest.spyOn(Math, 'random').mockReturnValue(1);
  expect([1, 2, 5, 6, 50].map((failures) => retryDelay(failures))).toEqual([
    1_000, 2_000, 16_000, 30_000, 30_000,
  ]);
  expect(retryDelay(50, 60_000)).toBe(60_000);
});

test('devices that lost the hub together do not all come back at the same moment', () => {
  jest.spyOn(Math, 'random').mockReturnValue(0);
  expect(retryDelay(1)).toBe(500);
});
