import { lettersThatFit } from './rest-of-a-cut';

const wide = [10, 4, 10, 4, 10];
const widthOf = (letters: number) => wide.slice(0, letters).reduce((sum, one) => sum + one, 0);

test.each([
  [9, 0],
  [10, 1],
  [23, 2],
  [24, 3],
  [38, 5],
  [100, 5],
])('in %s px the last whole letter is found', (room, letters) => {
  expect(lettersThatFit(wide.length, widthOf, room)).toBe(letters);
});
