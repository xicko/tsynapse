import { offsetToShow, placeWidth, sidesWithNotice, touchTarget, widestPlace } from './bar-places';

describe('the width of a place', () => {
  test.each([
    [320, 1],
    [382, 1],
    [403, 1],
    [382, 1.3],
    [312, 2],
  ])('in %i points with text times %d the last one is cut in half', (room, fontScale) => {
    const width = placeWidth(room, 10, fontScale);
    expect(width).toBeGreaterThanOrEqual(touchTarget);
    const cut = (room / width) % 1;
    expect(cut).toBeGreaterThan(0.45);
    expect(cut).toBeLessThan(0.55);
  });

  test('all of them share the room when they fit, up to a limit', () => {
    expect(placeWidth(690, 10, 1)).toBe(69);
    expect(placeWidth(690, 3, 1)).toBe(widestPlace);
  });
});

describe('the bar follows the open page', () => {
  const bar = { width: 70, count: 10, room: 385 };

  test('and does not move while that one is in view', () => {
    expect(offsetToShow(2, { ...bar, offset: 60 })).toBe(60);
  });

  test('and shows half of the next one on either side', () => {
    expect(offsetToShow(7, { ...bar, offset: 0 })).toBe(8 * 70 + 35 - 385);
    expect(offsetToShow(1, { ...bar, offset: 200 })).toBe(35);
  });

  test('and stops at both ends', () => {
    expect(offsetToShow(0, { ...bar, offset: 200 })).toBe(0);
    expect(offsetToShow(9, { ...bar, offset: 0 })).toBe(700 - 385);
    expect(offsetToShow(9, { ...bar, room: 700, offset: 0 })).toBe(0);
  });
});

test('a side with a notice out of view is marked', () => {
  const view = { offset: 100, room: 385 };
  expect(sidesWithNotice([0, 9], 70, view)).toEqual({ before: true, after: true });
  expect(sidesWithNotice([2, 5], 70, view)).toEqual({ before: false, after: false });
  expect(sidesWithNotice([], 70, view)).toEqual({ before: false, after: false });
});
