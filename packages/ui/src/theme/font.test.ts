import { appFont } from './font';

test('no step of the font is thin or smaller than 11', () => {
  const { size, weight } = appFont;
  expect(Math.min(...Object.values(size))).toBe(11);
  expect(Math.min(...Object.values(weight).map(Number))).toBe(400);
});
