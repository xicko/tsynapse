import { storage, storageKeys } from '@/storage/storage';

import { savedTabs, saveTabs, tabAfter, tabBeside, tabsWith } from './tabs';

const always = () => true;

test('a terminal that is opened stands behind the others, once', () => {
  expect(tabsWith(['one'], ['two'], always)).toEqual(['one', 'two']);
  expect(tabsWith(['one', 'two'], ['one'], always)).toEqual(['one', 'two']);
});

test('without a change the list stays the same one', () => {
  const tabs = ['one', 'two'];
  expect(tabsWith(tabs, ['two'], always)).toBe(tabs);
});

test('a terminal that is gone loses its tab', () => {
  expect(tabsWith(['one', 'two'], ['two'], (id) => id !== 'one')).toEqual(['two']);
});

test('the tab behind takes over, and at the end the one before', () => {
  expect(tabBeside(['one', 'two', 'three'], 'two')).toBe('three');
  expect(tabBeside(['one', 'two', 'three'], 'three')).toBe('two');
  expect(tabBeside(['one'], 'one')).toBeUndefined();
});

test('the steps go around', () => {
  const tabs = ['one', 'two', 'three'];
  expect(tabAfter(tabs, 'three', 1)).toBe('one');
  expect(tabAfter(tabs, 'one', -1)).toBe('three');
  expect(tabAfter(tabs, undefined, 1)).toBe('one');
  expect(tabAfter([], 'one', 1)).toBeUndefined();
});

test('the tabs are kept, and what cannot be read is no tab', () => {
  saveTabs(['one', 'two']);
  expect(savedTabs()).toEqual(['one', 'two']);
  storage.set(storageKeys.terminalTabs, '{"one":1}');
  expect(savedTabs()).toEqual([]);
  storage.set(storageKeys.terminalTabs, '[1,"two"');
  expect(savedTabs()).toEqual([]);
});
