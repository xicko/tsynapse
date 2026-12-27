import { roomBeside } from './room-beside';

const messagePart = (page: number, fontScale = 1) => roomBeside(page, fontScale).widest / page;

test.each([
  [320, 1, 32],
  [375, 1, 32],
  [1440, 1, 32],
  [375, 1.15, 36],
  [375, 2, 40],
  [1440, 3, 40],
  [280, 1, 27],
  [280, 2, 27],
  [200, 1, 20],
])('on a page of %i with text at %f a face is %i', (page, fontScale, face) => {
  expect(roomBeside(page, fontScale).face).toBe(face);
});

test.each([
  [280, 2],
  [320, 1],
  [320, 2],
  [375, 2],
  [450, 1],
])('on a page of %i with text at %f a message keeps two thirds of it', (page, fontScale) => {
  expect(messagePart(page, fontScale)).toBeGreaterThan(0.66);
});

test('in a wide window a message ends where the ones without a face ended', () => {
  const { face, widest } = roomBeside(1_440, 1);
  expect(face + 8 + widest).toBe(740);
});
