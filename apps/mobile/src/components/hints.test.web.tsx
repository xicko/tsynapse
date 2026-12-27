import { Pencil, Trash2 } from '@tamagui/lucide-icons';
import { Button, HintHost, IconButton, Name } from '@tsynapse/ui';
import { act, type ReactNode } from 'react';

import { drawInBrowser } from '@/testing/draw-in-browser';

const waits = 450;
const nothing = () => undefined;

let remove: (() => Promise<void>) | undefined;

const hint = () => document.querySelector('[role="tooltip"]')?.textContent;
const button = (name: string) => document.querySelector<HTMLElement>(`[aria-label="${name}"]`);
const pass = (duration: number) =>
  act(() => {
    jest.advanceTimersByTime(duration);
  });

function point(name: string, target: Element | null, about: object) {
  const event = Object.assign(new Event(name, { bubbles: true }), about);
  act(() => void target?.dispatchEvent(event));
}

const pointAt = (target: Element | null, pointerType = 'mouse') =>
  point('pointerover', target, { pointerType });

async function clear() {
  jest.useRealTimers();
  await remove?.();
  remove = undefined;
}

async function draw(content: ReactNode) {
  await clear();
  remove = await drawInBrowser(
    <>
      {content}
      <HintHost />
    </>,
  );
  jest.useFakeTimers();
}

beforeEach(() =>
  draw(
    <>
      <IconButton label="Rename" icon={Pencil} onPress={nothing} />
      <IconButton label="Delete" icon={Trash2} onPress={nothing} />
      <Button aria-label="Save the note" onPress={nothing}>
        Save
      </Button>
    </>,
  ),
);

afterEach(clear);

test('a button with only a picture says its name when the mouse rests on it', () => {
  pointAt(button('Rename'));
  pass(waits - 50);
  expect(hint()).toBeUndefined();
  pass(50);
  expect(hint()).toBe('Rename');
  pointAt(button('Delete'));
  pass(0);
  expect(hint()).toBe('Delete');
  pointAt(document.body);
  expect(hint()).toBeUndefined();
});

test('a hint stays while the pointer is on it, unless another one is there', () => {
  const at = (clientX: number, clientY: number) => ({ clientX, clientY, pointerType: 'mouse' });
  pointAt(button('Rename'));
  pass(waits);
  const box = document.querySelector('[role="tooltip"]');
  Object.assign(box ?? {}, { getBoundingClientRect: () => new DOMRect(100, 100, 80, 20) });
  point('pointerover', document.body, at(120, 97));
  point('pointermove', document.body, at(140, 110));
  expect(hint()).toBe('Rename');
  point('pointermove', document.body, at(140, 140));
  expect(hint()).toBeUndefined();

  pointAt(button('Rename'));
  pass(waits);
  point('pointerover', button('Delete'), at(140, 110));
  pass(0);
  expect(hint()).toBe('Delete');
});

test('a press takes the hint away, and it does not come back under the hand', () => {
  pointAt(button('Rename'));
  pass(waits);
  act(() => void button('Rename')?.dispatchEvent(new Event('pointerdown', { bubbles: true })));
  pointAt(button('Rename')?.firstElementChild ?? null);
  pass(waits * 2);
  expect(hint()).toBeUndefined();
  pointAt(document.body);
  pointAt(button('Rename'));
  pass(waits);
  expect(hint()).toBe('Rename');
});

test('a finger and a button that has words get no hint', () => {
  pointAt(button('Rename'), 'touch');
  pass(waits);
  expect(hint()).toBeUndefined();
  pointAt(button('Save the note'));
  pass(waits);
  expect(hint()).toBeUndefined();
});

test('a name that is cut shows all of it, and one that fits says nothing', async () => {
  const name = 'Q3 Board Deck — FINAL (revised) v12.pdf';
  await draw(<Name lines={1}>{name}</Name>);
  const carrier = document.querySelector('[data-hint-when-cut]');
  expect(carrier?.textContent).toBe(name);
  pointAt(carrier);
  pass(waits);
  expect(hint()).toBeUndefined();
  pointAt(document.body);
  Object.defineProperty(carrier?.firstElementChild, 'scrollWidth', { value: 2_000 });
  pointAt(carrier);
  pass(waits);
  expect(hint()).toBe(name);
});
