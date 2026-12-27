import { useEffect } from 'react';

import type * as FakeShell from '@/testing/fake-shell';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';
import { installFakeShell } from '@/testing/fake-shell';

import menu from '../../../desktop/src-tauri/menu.json';

import type { Entry } from './entry';
import { Errands } from './errands';
import { useActionEntries, usePageEntries } from './page-entries';
import { usePaletteStore } from './palette-store';

const mockGoTo = jest.fn();
const mockNavigate = jest.fn();
const mockClose = jest.fn();

jest.mock('expo-router', () => ({
  usePathname: () => '/devices',
  router: {
    push: jest.fn(),
    canDismiss: () => false,
    navigate: (to: unknown) => mockNavigate(to) as unknown,
  },
}));
jest.mock('@/desktop/shell', () => jest.requireActual<typeof FakeShell>('@/testing/fake-shell'));
jest.mock('@/navigation/close-sheets', () => ({ closeSheets: () => mockClose() as unknown }));
jest.mock('@/navigation/places', () => ({
  ...jest.requireActual<object>('@/navigation/places'),
  goTo: (name: string) => mockGoTo(name) as unknown,
}));

const shell = installFakeShell();
const drawn = jest.fn((_all: readonly Entry[]) => undefined);
const entries = () => drawn.mock.lastCall?.[0] ?? [];
const entryOf = (id: string) => entries().find((entry) => entry.id === id);

type Listed = { readonly id: string; readonly title: string; readonly key?: string };

const pages: readonly Listed[] = menu.pages;
const listed: readonly Listed[] = [
  menu.settings,
  menu.help,
  ...menu.new,
  ...menu.view.filter(({ id }) => id !== 'search'),
  ...pages,
];

function Page() {
  const all = [...usePageEntries(), ...useActionEntries()];
  useEffect(() => drawn(all));
  return <Errands />;
}

let remove: () => Promise<void>;

beforeEach(async () => {
  mockGoTo.mockReset();
  mockNavigate.mockReset();
  mockClose.mockReset().mockResolvedValue(undefined);
  jest.spyOn(navigator, 'userAgent', 'get').mockReturnValue('Windows');
  remove = await drawInBrowser(<Page />);
});

afterEach(async () => {
  await remove();
  jest.restoreAllMocks();
});

test('every entry of the menu exists here, with the same key', () => {
  for (const { id, key } of listed) {
    const entry = entryOf(id);
    expect({ id, found: entry !== undefined }).toEqual({ id, found: true });
    if (key) expect({ id, keys: entry?.keys }).toEqual({ id, keys: `Ctrl+${key}` });
  }
});

test('the menu lists the pages in the order and with the names of the sidebar', () => {
  const here = entries().filter(({ id }) => id.startsWith('page ') && id !== menu.settings.id);
  expect(pages.map(({ id, title }) => [id, title])).toEqual(
    here.map(({ id, label }) => [id, label]),
  );
});

test('an entry of the menu closes what is open and does the same as here', async () => {
  await shell.send('page storage');
  await doing(() => undefined);
  expect(mockClose).toHaveBeenCalledTimes(1);
  expect(mockGoTo.mock.calls).toEqual([['storage']]);
  await shell.send('page nodes');
  await doing(() => undefined);
  expect(mockGoTo).toHaveBeenLastCalledWith('devices');
  await shell.send('search');
  expect(usePaletteStore.getState().open).toBe(true);
  await shell.send('something unknown');
  expect(mockGoTo).toHaveBeenCalledTimes(2);
});

test('files from the file manager are fetched, and the palette makes room', async () => {
  usePaletteStore.getState().show();
  await shell.send('files to send');
  expect(shell.calls.takeFilesToSend).toHaveBeenCalledWith(500, 10_000);
  expect(usePaletteStore.getState().open).toBe(false);
  expect(mockNavigate).not.toHaveBeenCalled();
});

test('a click on a message opens what it is about', async () => {
  const fileId = '0197f5a0-0000-7000-8000-000000000001';
  usePaletteStore.getState().show();
  await shell.send({ category: 'files', fileId });
  await doing(() => undefined);
  expect(mockClose).toHaveBeenCalledTimes(1);
  expect(usePaletteStore.getState().open).toBe(false);
  expect(mockNavigate.mock.calls).toEqual([[{ pathname: '/storage', params: { open: fileId } }]]);
});

test('a message about something unknown leaves the page as it is', async () => {
  await shell.send({ category: 'something new' });
  await doing(() => undefined);
  expect(mockClose).not.toHaveBeenCalled();
  expect(mockNavigate).not.toHaveBeenCalled();
});
