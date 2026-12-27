import { roomBeside } from './room-beside';

const buttons = 96;
const usualShare = 0.88;

test.each([320, 375, 450])(
  'on a page of %i the buttons of a browser cost a message little',
  (page) => {
    const row = page - 58;
    const { widest } = roomBeside(page, 1);
    expect(widest - buttons).toBeGreaterThan(row * usualShare - buttons - 20);
  },
);
