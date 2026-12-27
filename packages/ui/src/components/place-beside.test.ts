import { placeBeside } from './place-beside';

const within = { left: 8, top: 8, width: 344, height: 624 };
const size = { width: 100, height: 30 };
const at = (top: number) => ({ left: 300, top, width: 44, height: 44 });

test.each([
  ['below', undefined, 100, 150],
  ['above, when there is no room below', undefined, 580, 544],
  ['above, when that is asked for', 'above', 500, 464],
  ['below, when there is no room above', 'above', 20, 70],
] as const)('it stands %s', (_, first, top, expected) => {
  const place = placeBeside({ beside: at(top), size, within, gap: 6, ...(first && { first }) });
  expect(place).toEqual({ left: 252, top: expected });
});
