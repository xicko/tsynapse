import { act } from 'react';

import { storage } from '@/storage/storage';
import { useThemeStore } from '@/theme/theme-store';

import { useDraftStore } from './draft-store';

function changeElsewhere(key: string, value: string | null) {
  if (value === null) storage.delete(key);
  else storage.set(key, value);
  act(() => void window.dispatchEvent(new StorageEvent('storage', { key: `tsynapse\\${key}` })));
}
const texts = () => useDraftStore.getState().texts;

test('what is typed or sent in another window is so here too', () => {
  useDraftStore.getState().write('agent/1', 'Look');
  useDraftStore.getState().write('agent/2', 'Wait');
  changeElsewhere('draft/agent/1', JSON.stringify({ text: 'Look again', typedAt: Date.now() }));
  expect(texts()).toEqual({ 'agent/1': 'Look again', 'agent/2': 'Wait' });
  changeElsewhere('draft/agent/1', null);
  expect(texts()).toEqual({ 'agent/2': 'Wait' });
});

test('the theme is the same in every window', () => {
  changeElsewhere('theme', 'light');
  expect(useThemeStore.getState()).toMatchObject({ choice: 'light', theme: 'light' });
});
