import { useState } from 'react';
import { View } from 'tamagui';

import { useOneKeyStore } from '@/keyboard/one-key-store';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { rememberNeighbor, useListKeys } from './list-keys';

const mockFocus = { here: true };
const mockShowNothing = jest.fn();
const removed = jest.fn();

jest.mock('expo-router', () => ({
  useIsFocused: () => mockFocus.here,
}));

type ListProps = { readonly names: readonly string[]; readonly withText?: boolean };

const leave = () => void mockShowNothing();

function List({ names, withText = false }: ListProps) {
  const [shown, setShown] = useState<string>();
  const panes = useListKeys(true, shown, leave);
  return (
    <>
      <View {...panes.list}>
        {names.map((name) => (
          <button
            key={name}
            aria-current={name === shown}
            onClick={() => setShown(name)}
            onKeyDown={({ key }) => {
              if (key === 'Delete') removed(name);
            }}
          >
            {name}
          </button>
        ))}
      </View>
      <View {...panes.details} aria-label="Details">
        <button>Rename</button>
        {withText ? <textarea /> : null}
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
  mockShowNothing.mockReset();
  removed.mockReset();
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

test('J and K move like the arrows, by their place on a Mongolian keyboard, until turned off', async () => {
  const remove = await drawInBrowser(<List names={['one', 'two', 'three']} />);
  await press('j');
  await press('о', { code: 'KeyJ' });
  expect(current()).toBe('two');
  await press('k');
  expect(current()).toBe('one');
  await press('j', {}, field());
  await press('J', { shiftKey: true });
  await press('j', { ctrlKey: true });
  await doing(() => useOneKeyStore.getState().setOn(false));
  await press('j');
  expect(current()).toBe('one');
  await press('ArrowDown');
  expect(current()).toBe('two');
  await doing(() => useOneKeyStore.getState().setOn(true));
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

test('Enter goes into the details, Escape comes back and then closes them', async () => {
  const remove = await drawInBrowser(<List names={['one', 'two']} />);
  await press('Enter');
  await press('Escape');
  expect(document.activeElement).toBe(document.body);
  expect(mockShowNothing).not.toHaveBeenCalled();
  await press('ArrowDown');
  await press('Enter');
  expect(document.activeElement?.getAttribute('aria-label')).toBe('Details');
  await press('Escape', {}, document.activeElement ?? document.body);
  expect(document.activeElement?.textContent).toBe('one');
  await press('Escape', {}, document.activeElement ?? document.body);
  expect(mockShowNothing).toHaveBeenCalledTimes(1);
  await remove();
});

test('Enter goes to the text of what is shown, but a button keeps its own Enter', async () => {
  const remove = await drawInBrowser(<List names={['one']} withText />);
  await press('ArrowDown');
  const other = document.querySelector('[aria-label=Details] button') ?? document.body;
  await press('Enter', {}, other);
  expect(document.activeElement).toBe(document.body);
  await press('Enter');
  expect(document.activeElement?.tagName).toBe('TEXTAREA');
  await remove();
});

test('Enter with Control presses the row and says that the key was held', async () => {
  const remove = await drawInBrowser(<List names={['one', 'two']} />);
  const row = [...document.querySelectorAll('[aria-current]')].at(1) ?? document.body;
  const held: boolean[] = [];
  row.addEventListener('click', (event) => held.push((event as MouseEvent).ctrlKey));
  await press('Enter', { ctrlKey: true }, row);
  await press('Enter', { ctrlKey: true, shiftKey: true }, row);
  await press('Enter', { ctrlKey: true });
  expect(held).toEqual([true]);
  await remove();
});

test('Delete is for the row that is shown, wherever the focus is not on something else', async () => {
  const remove = await drawInBrowser(<List names={['one', 'two']} />);
  await press('Delete');
  expect(removed).not.toHaveBeenCalled();
  await press('ArrowDown');
  await press('ArrowDown');
  await press('Delete', { repeat: true });
  await press('Delete', {}, field());
  await press('Delete', {}, document.querySelector('[aria-label=Details] button') ?? field());
  expect(removed).not.toHaveBeenCalled();
  await press('Delete');
  expect(removed.mock.calls).toEqual([['two']]);
  await remove();
});
