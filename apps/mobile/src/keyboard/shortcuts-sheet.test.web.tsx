import { SheetHost, SheetManager } from '@tsynapse/ui/sheets';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { useOneKeyStore } from './one-key-store';
import { ShortcutsSheet } from './shortcuts-sheet';

const sheets = { 'shortcuts-sheet': ShortcutsSheet };
const keys = () =>
  [...document.querySelectorAll('[role=img]')].map((all) => all.getAttribute('aria-label'));
const shortList = 'Question mark or Control Slash';
const oneKey = () => document.querySelector<HTMLElement>('[role=switch]');

afterEach(() => useOneKeyStore.getState().setOn(true));

test('the list says that the keys alone are off, and turns them on again', async () => {
  const remove = await drawInBrowser(<SheetHost sheets={sheets} />);
  await doing(() => void SheetManager.show('shortcuts-sheet'));
  expect(keys()).toEqual(expect.arrayContaining(['Slash', shortList, 'N', 'G D']));
  await doing(() => oneKey()?.click());
  expect(keys().filter((label) => label === 'Off')).toHaveLength(11);
  expect(keys()).not.toContain(shortList);
  expect(keys()).toEqual(expect.arrayContaining(['Control Slash', 'Down or Up']));
  await doing(() => oneKey()?.click());
  expect(keys()).toEqual(expect.arrayContaining(['Slash', shortList]));
  await remove();
});
