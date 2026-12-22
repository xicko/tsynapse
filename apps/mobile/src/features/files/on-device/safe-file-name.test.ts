import { safeFileName } from './safe-file-name';

test.each([
  ['report 2026.pdf', 'report 2026.pdf'],
  ['../../etc/passwd', '_.._etc_passwd'],
  ['C:\\temp\\a.txt', 'C__temp_a.txt'],
  ['100% #1?.txt', '100_ _1_.txt'],
  ['.hidden', 'hidden'],
  ['name. ', 'name'],
  ['line\nbreak\u0000.txt', 'line_break_.txt'],
  ['..', 'file'],
  ['   ', 'file'],
  ['зураг 📷.jpg', 'зураг 📷.jpg'],
])('%j is stored as %j', (name, stored) => {
  expect(safeFileName(name)).toBe(stored);
});

test('a long name keeps its extension and never cuts a character in half', () => {
  const stored = safeFileName(`${'📷'.repeat(100)}.jpeg`);
  expect(new TextEncoder().encode(stored).length).toBeLessThanOrEqual(200);
  expect(stored).toMatch(/^(📷)+\.jpeg$/u);
});

test('a long text after the last dot is not an extension', () => {
  expect(safeFileName(`a.${'b'.repeat(300)}`)).toHaveLength(200);
});
