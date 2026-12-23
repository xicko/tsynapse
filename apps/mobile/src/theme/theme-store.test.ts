import { act } from '@testing-library/react-native';
import type * as ReactNative from 'react-native';

import type * as Storage from '@/storage/storage';

import type * as ThemeStore from './theme-store';

type Listener = Parameters<typeof ReactNative.Appearance.addChangeListener>[0];
type Scheme = 'light' | 'dark';

let system: Scheme = 'light';
const listeners: Listener[] = [];

function load(saved?: string) {
  let store!: typeof ThemeStore.useThemeStore;
  jest.isolateModules(() => {
    const native = jest.requireActual<typeof ReactNative>('react-native');
    jest.spyOn(native.Appearance, 'getColorScheme').mockImplementation(() => system);
    jest.spyOn(native.Appearance, 'addChangeListener').mockImplementation((listener) => {
      listeners.push(listener);
      return { remove: () => undefined };
    });
    const { storage, storageKeys } = jest.requireActual<typeof Storage>('@/storage/storage');
    if (saved) storage.set(storageKeys.theme, saved);
    ({ useThemeStore: store } = jest.requireActual<typeof ThemeStore>('./theme-store'));
  });
  return store;
}

const changeSystem = (colorScheme: Scheme) =>
  act(() => {
    system = colorScheme;
    for (const listener of listeners) listener({ colorScheme });
  });

beforeEach(() => {
  system = 'light';
  listeners.length = 0;
});

afterEach(() => jest.restoreAllMocks());

test('follows the system until a theme is chosen, and again afterwards', () => {
  const store = load();
  expect(store.getState()).toMatchObject({ choice: 'system', theme: 'light' });
  changeSystem('dark');
  expect(store.getState().theme).toBe('dark');

  act(() => store.getState().choose('light'));
  changeSystem('light');
  changeSystem('dark');
  expect(store.getState().theme).toBe('light');

  act(() => store.getState().choose('system'));
  expect(store.getState().theme).toBe('dark');
});

test.each([
  ['dark', 'dark'],
  ['light', 'light'],
  ['blue', 'system'],
])('a saved “%s” means %s', (saved, choice) => {
  expect(load(saved).getState().choice).toBe(choice);
});
