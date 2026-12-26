import { placeBeside } from './place-beside';

const within = { left: 8, top: 8, width: 344, height: 624 };
const size = { width: 200, height: 100 };
const at = (left: number, top: number) =>
  placeBeside({ beside: { left, top, width: 44, height: 44 }, size, within, gap: 6 });

test('it stands under the middle of what opened it', () => {
  expect(at(150, 100)).toEqual({ left: 72, top: 150 });
});

test('it stays in the window, and stands above when there is no room below', () => {
  expect(at(0, 100).left).toBe(8);
  expect(at(316, 100).left).toBe(152);
  expect(at(150, 580)).toEqual({ left: 72, top: 474 });
});

test('it never leaves the top when neither side has room', () => {
  const tall = { width: 200, height: 610 };
  const beside = { left: 150, top: 300, width: 44, height: 44 };
  expect(placeBeside({ beside, size: tall, within, gap: 6 }).top).toBe(8);
});
