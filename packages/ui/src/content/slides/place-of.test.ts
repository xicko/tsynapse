import { pageAt, placeOf } from './place-of';

const usual = { width: 300, count: 4, isMirrored: false };
const mirrored = { ...usual, isMirrored: true };

test('from right to left the first page lies at the end', () => {
  expect([1, 4].map((page) => placeOf(page, usual))).toEqual([0, 900]);
  expect([1, 4].map((page) => placeOf(page, mirrored))).toEqual([900, 0]);
});

test('each page is found again at its own place, and no page past the ends', () => {
  for (const way of [usual, mirrored]) {
    for (const page of [1, 2, 3, 4]) expect(pageAt(placeOf(page, way), way)).toBe(page);
  }
  expect(pageAt(1300, usual)).toBe(4);
  expect(pageAt(0, { ...usual, width: 0 })).toBe(1);
});
