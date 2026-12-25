import { createArrivals } from './arrivals';

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

function opened(...keys: string[]) {
  const arrivals = createArrivals();
  arrivals.saw(keys);
  return arrivals;
}

test('what is there when the page opens has not just arrived', () => {
  expect(createArrivals().newIn(['1', '2'])).toEqual([]);
  expect(opened('1', '2').isEntering('2')).toBe(false);
});

test('only what comes at the end arrives, not what is loaded from before', () => {
  const arrivals = opened('10', '12');
  expect(arrivals.newIn(['4', '7', '10', '12', '14'])).toEqual(['14']);
  expect(arrivals.newIn(['4', '7', '10', '12'])).toEqual([]);
});

test('many at once are not an arrival', () => {
  expect(opened('1').newIn(['1', '2', '3', '4', '5'])).toEqual([]);
});

test('a row may enter a little later than its event, but only once', () => {
  const arrivals = opened('1');
  arrivals.saw(['1', '2']);
  expect(arrivals.isEntering('2')).toBe(true);
  arrivals.entered('2');
  expect(arrivals.isEntering('2')).toBe(false);
  arrivals.saw(['1', '2', '3']);
  jest.advanceTimersByTime(1_000);
  expect(arrivals.isEntering('3')).toBe(false);
});
