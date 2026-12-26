import { Pencil, Trash2 } from '@tamagui/lucide-icons';
import { Button, HintHost, IconButton } from '@tsynapse/ui';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

const waits = 450;
const nothing = () => undefined;

let remove: () => Promise<void>;

const hint = () => document.querySelector('[role="tooltip"]')?.textContent;
const button = (name: string) => document.querySelector<HTMLElement>(`[aria-label="${name}"]`);
const pass = (duration: number) =>
  doing(() => {
    jest.advanceTimersByTime(duration);
  });

async function pointAt(target: Element | null, pointerType = 'mouse') {
  const event = Object.assign(new Event('pointerover', { bubbles: true }), { pointerType });
  await doing(() => void target?.dispatchEvent(event));
}

beforeEach(async () => {
  jest.useFakeTimers();
  remove = await drawInBrowser(
    <>
      <IconButton label="Rename" icon={Pencil} onPress={nothing} />
      <IconButton label="Delete" icon={Trash2} onPress={nothing} />
      <Button aria-label="Save the note" onPress={nothing}>
        Save
      </Button>
      <HintHost />
    </>,
  );
});

afterEach(async () => {
  await remove();
  jest.useRealTimers();
});

test('a button with only a picture says its name when the mouse rests on it', async () => {
  await pointAt(button('Rename'));
  await pass(waits - 50);
  expect(hint()).toBeUndefined();
  await pass(50);
  expect(hint()).toBe('Rename');
  await pointAt(button('Delete'));
  await pass(0);
  expect(hint()).toBe('Delete');
  await pointAt(document.body);
  expect(hint()).toBeUndefined();
});

test('a press takes the hint away, and it does not come back under the hand', async () => {
  await pointAt(button('Rename'));
  await pass(waits);
  await doing(
    () => void button('Rename')?.dispatchEvent(new Event('pointerdown', { bubbles: true })),
  );
  await pointAt(button('Rename')?.firstElementChild ?? null);
  await pass(waits * 2);
  expect(hint()).toBeUndefined();
  await pointAt(document.body);
  await pointAt(button('Rename'));
  await pass(waits);
  expect(hint()).toBe('Rename');
});

test('a finger and a button that has words get no hint', async () => {
  await pointAt(button('Rename'), 'touch');
  await pass(waits);
  expect(hint()).toBeUndefined();
  await pointAt(button('Save the note'));
  await pass(waits);
  expect(hint()).toBeUndefined();
});
