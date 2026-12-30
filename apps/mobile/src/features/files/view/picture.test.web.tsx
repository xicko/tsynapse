import { drawInBrowser, whenDrawn } from '@/testing/draw-in-browser';

import { Picture } from './picture.web';

const address = 'http://hub.test:7420/api/v1/explorer/thumbnail?path=a.jpg';
let tell: (isIntersecting: boolean) => void;

beforeEach(() => {
  class Watcher implements Partial<IntersectionObserver> {
    constructor(seen: (changes: { isIntersecting: boolean }[]) => void) {
      tell = (isIntersecting) => seen([{ isIntersecting }]);
    }
    observe() {}
    disconnect() {}
  }
  Object.assign(window, { IntersectionObserver: Watcher });
});

async function draw() {
  const leave = await drawInBrowser(
    <Picture address={address} label="Rose" fit="cover" onFailed={jest.fn()} />,
  );
  const picture = await whenDrawn('img');
  const load = (isOver: boolean) => Object.defineProperty(picture, 'complete', { value: isOver });
  return { leave, load, asked: () => picture.getAttribute('src') };
}

test('a picture is asked for near the screen, and given up when it is scrolled away', async () => {
  const { leave, load, asked } = await draw();
  load(false);
  expect(asked()).toBeNull();
  tell(true);
  expect(asked()).toBe(address);
  tell(false);
  expect(asked()).toBeNull();
  tell(true);
  expect(asked()).toBe(address);
  await leave();
  expect(asked()).toBeNull();
});

test('a picture that came stays when it is scrolled away', async () => {
  const { leave, load, asked } = await draw();
  load(true);
  tell(true);
  tell(false);
  expect(asked()).toBe(address);
  await leave();
});
