import { useState } from 'react';
import { View } from 'tamagui';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { rememberNeighbor, useArrowsInList } from './arrows-in-list';

const mockFocus = { here: true };

jest.mock('expo-router', () => ({ useIsFocused: () => mockFocus.here }));

function List({ names }: { readonly names: readonly string[] }) {
  const [shown, setShown] = useState<string>();
  const pane = useArrowsInList(true, shown);
  return (
    <>
      <View {...pane}>
        {names.map((name) => (
          <button key={name} aria-current={name === shown} onClick={() => setShown(name)}>
            {name}
          </button>
        ))}
      </View>
      <input />
    </>
  );
}

const current = () => document.querySelector('[aria-current=true]')?.textContent;

async function press(key: string, keys: KeyboardEventInit = {}, target: Element = document.body) {
  const event = new KeyboardEvent('keydown', { key, ...keys, bubbles: true, cancelable: true });
  await doing(() => target.dispatchEvent(event));
}

const field = () => document.querySelector('input') ?? document.body;

beforeEach(() => {
  mockFocus.here = true;
});

test('the arrow keys move through the list and stop at its ends', async () => {
  const remove = await drawInBrowser(<List names={['one', 'two', 'three']} />);
  await press('ArrowDown');
  expect(current()).toBe('one');
  await press('ArrowDown');
  await press('ArrowDown');
  await press('ArrowDown');
  expect(current()).toBe('three');
  await press('ArrowUp');
  expect(current()).toBe('two');
  await remove();
});

test('typing, other keys and an open dialog leave the list alone', async () => {
  const remove = await drawInBrowser(<List names={['one', 'two']} />);
  await press('ArrowDown', {}, field());
  await press('ArrowDown', { metaKey: true });
  const dialog = document.body.appendChild(document.createElement('div'));
  dialog.setAttribute('role', 'dialog');
  await press('ArrowDown');
  expect(current()).toBeUndefined();
  dialog.remove();
  await press('ArrowDown');
  expect(current()).toBe('one');
  await remove();
});

test('a page behind another one does not listen', async () => {
  mockFocus.here = false;
  const remove = await drawInBrowser(<List names={['one']} />);
  await press('ArrowDown');
  expect(current()).toBeUndefined();
  await remove();
});

test('the neighbor is remembered from before the deletion', async () => {
  const remove = await drawInBrowser(<List names={['one', 'two', 'three']} />);
  await press('ArrowDown');
  await press('ArrowDown');
  const showNext = rememberNeighbor();
  await doing(() => expect(showNext()).toBe(true));
  expect(current()).toBe('three');
  const showLast = rememberNeighbor();
  await doing(() => expect(showLast()).toBe(true));
  expect(current()).toBe('two');
  await remove();
  expect(showLast()).toBe(false);
});
