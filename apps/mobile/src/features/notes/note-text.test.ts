import { isLong, lengthOf, unsentPart } from './note-text';

test('counts characters as the hub does', () => {
  expect(lengthOf('a😀é')).toBe(3);
});

test('keeps what was typed while the note was on its way', () => {
  expect(unsentPart('Buy milk', 'Buy milk')).toBe('');
  expect(unsentPart('Buy milk\nand eggs', 'Buy milk')).toBe('and eggs');
  expect(unsentPart('Something else', 'Buy milk')).toBe('Something else');
});

test('a note is long by its text or by its lines', () => {
  expect(isLong('short')).toBe(false);
  expect(isLong('a'.repeat(1_000))).toBe(true);
  expect(isLong('a\n'.repeat(20))).toBe(true);
});
