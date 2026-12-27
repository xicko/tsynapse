import { firstInAList, inAList } from './in-a-list';

test('names one, two and more things in one sentence', () => {
  expect(inAList([])).toBe('');
  expect(inAList(['desk'])).toBe('desk');
  expect(inAList(['desk', 'attic'])).toBe('desk and attic');
  expect(inAList(['desk', 'attic', 'studio'])).toBe('desk, attic and studio');
});

test('counts what it does not name', () => {
  const names = ['a', 'b', 'c', 'd'];
  expect(firstInAList(names, 4)).toBe('a, b, c and d');
  expect(firstInAList(names, 3)).toBe('a, b, c and 1 more');
  expect(firstInAList(names, 2, 1_204)).toBe('a, b and 1,202 more');
});
