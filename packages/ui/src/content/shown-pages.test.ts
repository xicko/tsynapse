import { inside, shownPages } from './shown-pages';

const inWords = (page: number, pages: number, places: number) =>
  shownPages(page, pages, places)
    .map((place) => (typeof place === 'number' ? place : '…'))
    .join(' ');

test.each([
  [1, 7, 7, '1 2 3 4 5 6 7'],
  [1, 20, 7, '1 2 3 4 5 … 20'],
  [4, 20, 7, '1 2 3 4 5 … 20'],
  [5, 20, 7, '1 … 4 5 6 … 20'],
  [16, 20, 7, '1 … 15 16 17 … 20'],
  [17, 20, 7, '1 … 16 17 18 19 20'],
  [20, 20, 7, '1 … 16 17 18 19 20'],
  [3, 20, 5, '1 2 3 … 20'],
  [4, 20, 5, '1 … 4 … 20'],
  [18, 20, 5, '1 … 18 19 20'],
])('page %i of %i in %i places shows %s', (page, pages, places, shown) => {
  expect(inWords(page, pages, places)).toBe(shown);
});

test('the row never changes its length, and always has the page, the first and the last one', () => {
  for (const places of [5, 7]) {
    for (let page = 1; page <= 30; page += 1) {
      const shown = shownPages(page, 30, places);
      expect(shown).toHaveLength(places);
      expect(new Set(shown).size).toBe(places);
      expect(shown).toEqual(expect.arrayContaining([1, page, 30]));
    }
  }
});

test('a page that is not there becomes the nearest one', () => {
  expect([0, -3, 4.8, 99, Number.NaN].map((page) => inside(page, 9))).toEqual([1, 1, 4, 9, 1]);
  expect(inside(3, 0)).toBe(1);
});
