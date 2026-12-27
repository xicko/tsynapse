import { drawInBrowser } from '@/testing/draw-in-browser';

import { LeastHeight } from './least-height';

const mockPath = jest.fn(() => '/agents');
jest.mock('expo-router', () => ({ usePathname: () => mockPath() }));

async function leastAt(width: number, height: number) {
  const takeAway = await drawInBrowser(
    <LeastHeight>
      <p>A page</p>
    </LeastHeight>,
    width,
    height,
  );
  const least = document.querySelector('p')?.parentElement?.style.flexBasis;
  await takeAway();
  return least;
}

test('a window that is too low for the parts that stay in place scrolls as a whole', async () => {
  expect(await leastAt(640, 400)).toBe('0px');
  expect(await leastAt(320, 256)).toBe('640px');
});

test('a phone on its side keeps the last line of a terminal and its keys in the window', async () => {
  mockPath.mockReturnValue('/terminal');
  expect(await leastAt(800, 360)).toBe('280px');
  expect(await leastAt(320, 256)).toBe('280px');
});
