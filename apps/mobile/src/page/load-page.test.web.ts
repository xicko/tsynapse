import { loadPageOnce } from './load-page';
import { isPageOfHub } from './page-of-hub';

beforeEach(() => window.sessionStorage.clear());
afterEach(() => jest.restoreAllMocks());

test('a page loads itself again once, and again only after a while', () => {
  const load = jest.fn();
  const clock = jest.spyOn(Date, 'now').mockReturnValue(1_766_534_400_000);
  expect(loadPageOnce(load)).toBe(true);
  expect(loadPageOnce(load)).toBe(false);
  clock.mockReturnValue(1_766_534_400_000 + 61_000);
  expect(loadPageOnce(load)).toBe(true);
  expect(load).toHaveBeenCalledTimes(2);
});

test('a browser that keeps nothing does not go round', () => {
  const load = jest.fn();
  jest.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
    throw new Error('the storage is full');
  });
  expect(loadPageOnce(load)).toBe(false);
  expect(load).not.toHaveBeenCalled();
});

test('only a page that this hub sent follows the hub', () => {
  expect(isPageOfHub(window.location.origin)).toBe(true);
  expect(isPageOfHub('https://another.example.ts.net')).toBe(false);
  expect(isPageOfHub(null)).toBe(false);
});
