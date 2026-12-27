import { Trash2 } from '@tamagui/lucide-icons';
import { IconButton } from '@tsynapse/ui';

import { doing, drawInBrowser, whenDrawn } from '@/testing/draw-in-browser';

import { NoteBubble } from './note-bubble';
import { roomBeside } from './room-beside';

let remove: () => Promise<void>;

const draw = (own: boolean) =>
  drawInBrowser(
    <NoteBubble
      body="Milk"
      own={own}
      sender="laptop"
      room={roomBeside(375, 1, false)}
      startsRun
      endsRun
      menu={[]}
      tools={<IconButton icon={Trash2} label="Delete message" onPress={() => undefined} />}
    />,
    375,
  );

const part = (label: string) =>
  document.querySelector<HTMLElement>(`[aria-label="${label}"]`) ?? document.body;
const takesAPress = () => {
  let place: HTMLElement | null = part('Delete message');
  while (place && getComputedStyle(place).pointerEvents !== 'none') place = place.parentElement;
  return place === null;
};
const words = () =>
  [...document.querySelectorAll('span')].find(({ textContent }) => textContent === 'Milk');

beforeEach(async () => {
  remove = await draw(false);
});

afterEach(() => remove());

test('the buttons over a message take no press before they are seen', async () => {
  expect(takesAPress()).toBe(false);
  await doing(() => words()?.click());
  expect(takesAPress()).toBe(true);
});

test('the keyboard reaches the buttons and shows them', async () => {
  await doing(() => part('Delete message').focus());
  expect(takesAPress()).toBe(true);
});

test('a message says who wrote it, not only by its side', async () => {
  expect((await whenDrawn('[aria-label="Message from laptop"]')).textContent).toContain('Milk');
  await remove();
  remove = await draw(true);
  expect((await whenDrawn('[aria-label="Your message"]')).textContent).toBe('Milk');
});
