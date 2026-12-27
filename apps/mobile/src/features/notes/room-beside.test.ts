import { roomBeside } from './room-beside';

const partOf = (page: number, fontScale = 1) => roomBeside(page, fontScale, false).widest / page;

test.each([
  [320, 1, 32],
  [375, 1, 32],
  [375, 1.15, 36],
  [375, 2, 40],
  [280, 1, 32],
  [230, 1, 32],
  [200, 1, 26],
  [140, 1, 20],
])('on a phone of %i with text at %f a face is %i', (page, fontScale, face) => {
  expect(roomBeside(page, fontScale, false).face).toBe(face);
});

test.each([360, 375, 412, 450])('on a phone of %i a message takes 80 percent of it', (page) => {
  expect(partOf(page)).toBeGreaterThan(0.79);
  expect(partOf(page)).toBeLessThanOrEqual(0.8);
  expect(roomBeside(page, 1, false).widestOwn).toBe(Math.floor(page * 0.8));
});

test.each([
  [280, 2],
  [320, 1],
  [320, 2],
  [375, 2],
])('on a page of %i with text at %f a message keeps two thirds of it', (page, fontScale) => {
  expect(partOf(page, fontScale)).toBeGreaterThan(0.66);
});

test.each([700, 1_440])(
  'in a window of %i a message ends where it ended without a face',
  (page) => {
    const { face, widest, widestOwn } = roomBeside(page, 1, true);
    expect(Math.abs(face + 8 + widest - widestOwn)).toBeLessThanOrEqual(1);
  },
);
