import { act } from '@testing-library/react-native';
import type * as ReactNative from 'react-native';

import type * as Speak from '@/language/speak';
import type * as Storage from '@/storage/storage';

import type * as ThemeStore from './theme-store';

const mockShowColor = jest.fn();

const mockLook = { setColor: jest.fn(), fadeOutPicture: jest.fn() };

jest.mock('@tsynapse/ui', () => ({ usualColor: 'indigo', showColor: mockShowColor }));
jest.mock('tsynapse-native', () => ({ tsynapseNative: { look: mockLook } }));

type Listener = Parameters<typeof ReactNative.Appearance.addChangeListener>[0];
type Scheme = 'light' | 'dark';

let system: Scheme = 'light';
const listeners: Listener[] = [];

function load(saved?: string, color?: string) {
  let store!: typeof ThemeStore.useThemeStore;
  jest.isolateModules(() => {
    jest.requireActual<typeof Speak>('@/language/speak').speak('en');
    const native = jest.requireActual<typeof ReactNative>('react-native');
    jest.spyOn(native.Appearance, 'getColorScheme').mockImplementation(() => system);
    jest.spyOn(native.Appearance, 'addChangeListener').mockImplementation((listener) => {
      listeners.push(listener);
      return { remove: () => undefined };
    });
    const { storage, storageKeys } = jest.requireActual<typeof Storage>('@/storage/storage');
    if (saved) storage.set(storageKeys.theme, saved);
    if (color) storage.set(storageKeys.color, color);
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

test.each([
  ['teal', 'teal'],
  ['mauve', 'indigo'],
  [undefined, 'indigo'],
])('a saved color “%s” opens in %s', (saved, color) => {
  mockShowColor.mockClear();
  expect(load(undefined, saved).getState().color).toBe(color);
  expect(mockShowColor.mock.calls).toEqual(color === 'indigo' ? [] : [[color]]);
});

test.each([
  ['fades out', () => Promise.resolve()],
  ['cannot be taken', () => Promise.reject(new Error('no picture'))],
])('a phone changes the color once a picture of the page %s', async (_, fadeOutPicture) => {
  jest.clearAllMocks();
  mockLook.fadeOutPicture.mockImplementation(fadeOutPicture);
  const store = load();
  store.getState().chooseColor('green');
  expect(store.getState().color).toBe('indigo');
  await act(() => Promise.resolve());
  expect(store.getState().color).toBe('green');
  expect(mockShowColor.mock.calls).toEqual([['green']]);
  expect(mockLook.setColor.mock.calls).toEqual([['green']]);
});
