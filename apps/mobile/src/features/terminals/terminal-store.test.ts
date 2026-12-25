import { storage, storageKeys } from '@/storage/storage';

import { likelySize, useTerminalStore } from './terminal-store';

const phoneWindow = { width: 390, height: 844 };

type Storage = { readonly storage: typeof storage };
type Store = { readonly useTerminalStore: typeof useTerminalStore };

function textSizeAfterSaving(saved: number): number | undefined {
  let textSize: number | undefined;
  jest.isolateModules(() => {
    jest
      .requireActual<Storage>('@/storage/storage')
      .storage.set(storageKeys.terminalTextSize, saved);
    textSize = jest.requireActual<Store>('./terminal-store').useTerminalStore.getState().textSize;
  });
  return textSize;
}

beforeEach(() => useTerminalStore.setState(useTerminalStore.getInitialState(), true));

test('the size of the text stays readable and is remembered', () => {
  const { setTextSize } = useTerminalStore.getState();
  setTextSize(3);
  expect(useTerminalStore.getState().textSize).toBe(9);
  setTextSize(99);
  expect(useTerminalStore.getState().textSize).toBe(24);
  expect(storage.getNumber(storageKeys.terminalTextSize)).toBe(24);
});

test.each([
  [17, 17],
  [2, 13],
  [Number.NaN, 13],
])('a saved size of %s starts as %s', (saved, expected) => {
  expect(textSizeAfterSaving(saved)).toBe(expected);
});

test('a new terminal starts with the size of the last one, or a likely one', () => {
  expect(likelySize(phoneWindow)).toEqual({ columns: 47, rows: 32 });
  expect(likelySize({ width: 1, height: 1 })).toEqual({ columns: 20, rows: 5 });
  useTerminalStore.getState().rememberSize({ columns: 44, rows: 30 });
  expect(likelySize(phoneWindow)).toEqual({ columns: 44, rows: 30 });
});

test('new terminals go on without their node until that is switched off', () => {
  expect(useTerminalStore.getState().outlivesNode).toBe(true);
  useTerminalStore.getState().setOutlivesNode(false);
  expect(useTerminalStore.getState().outlivesNode).toBe(false);
  expect(storage.getBoolean(storageKeys.terminalOutlivesNode)).toBe(false);
});
