import { isLong, lengthOf } from './note-text';

test('counts characters as the hub does', () => {
  expect(lengthOf('a😀é')).toBe(3);
});

test('a note is long by its text or by its lines', () => {
  expect(isLong('short')).toBe(false);
  expect(isLong('a'.repeat(1_000))).toBe(true);
  expect(isLong('a\n'.repeat(20))).toBe(true);
});
