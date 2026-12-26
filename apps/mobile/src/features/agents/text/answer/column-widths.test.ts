import { columnWidths } from './column-widths';

test.each([
  ['Name', 40],
  ['Commands', 80],
  ['Measurements', 112],
])('the heading %s has room for bold letters in one line', (word, inBold) => {
  const [width] = columnWidths({ header: [word], rows: [] });
  expect(width).toBeGreaterThanOrEqual(inBold);
});

test('a long text gets several lines, and the table scrolls instead', () => {
  const long = 'Some words that need more than one line on a phone.';
  expect(columnWidths({ header: ['a', long], rows: [] })).toEqual([32, 288]);
});
