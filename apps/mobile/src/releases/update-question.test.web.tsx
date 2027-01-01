import { useTypedText } from '@tsynapse/ui';
import { getSheetStack, SheetHost } from '@tsynapse/ui/sheets';
import { usePathname } from 'expo-router';
import { useState } from 'react';

import type { DesktopState } from '@/desktop/desktop-shell';
import { useDesktopStore } from '@/desktop/desktop-store';
import { storage } from '@/storage/storage';
import firstState from '@/testing/desktop-state.json';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { UpdateQuestion } from './update-question';
import { UpdateSheet, updateSheet } from './update-sheet';

const mockShell = {
  putOffUpdate: jest.fn(() => Promise.resolve()),
  checkForUpdate: jest.fn(() => Promise.resolve()),
};

jest.mock('expo-router', () => ({
  usePathname: jest.fn(() => '/devices'),
  useUnstableGlobalHref: () => '/devices',
}));
jest.mock('@/desktop/shell', () => ({ findShell: () => mockShell }));
const mockHub = { listen: () => () => undefined, api: { GET: () => new Promise(() => undefined) } };

jest.mock('@/hub/hub-session', () => ({ useHub: () => mockHub }));
jest.mock('@/page/tell-missing', () => ({ tellMissing: jest.fn() }));

const release = '2026-12-24-ba9876543210';

function Typing() {
  const [text, setText] = useState('');
  useTypedText(text);
  return <button type="button" onClick={() => setText('half a name')} />;
}

const show = (update: DesktopState['update']) =>
  doing(() => useDesktopStore.setState({ state: { ...(firstState as DesktopState), update } }));

const look = (visibility: DocumentVisibilityState) =>
  doing(() => {
    jest.spyOn(document, 'visibilityState', 'get').mockReturnValue(visibility);
    document.dispatchEvent(new Event('visibilitychange'));
  });

const asksHere = () => !window.dispatchEvent(new Event('ask-update', { cancelable: true }));
const isOpen = () => getSheetStack().some(({ id }) => id === updateSheet);

let remove: () => Promise<void>;

async function open() {
  await look('visible');
  remove = await drawInBrowser(
    <>
      <SheetHost sheets={{ [updateSheet]: UpdateSheet }} />
      <UpdateQuestion />
      <Typing />
    </>,
  );
}

beforeEach(async () => {
  storage.clearAll();
  jest.mocked(usePathname).mockReturnValue('/devices');
  await show({ step: 'nothing-newer' });
});
afterEach(async () => {
  await remove();
  jest.restoreAllMocks();
});

test('a page that somebody sees asks by itself, before and while the question is open', async () => {
  await open();
  expect(asksHere()).toBe(true);
  await show({ step: 'on-hub', release });
  expect(isOpen()).toBe(true);
  expect(asksHere()).toBe(true);
});

test('a page that nobody sees leaves the question to the app', async () => {
  await open();
  await look('hidden');
  await show({ step: 'on-hub', release });
  expect(asksHere()).toBe(false);
  await look('visible');
  expect(isOpen()).toBe(true);
});

test('a terminal and typed text leave the question to the app', async () => {
  jest.mocked(usePathname).mockReturnValue('/terminal');
  await open();
  expect(asksHere()).toBe(false);
  await remove();
  jest.mocked(usePathname).mockReturnValue('/devices');
  await open();
  expect(asksHere()).toBe(true);
  await doing(() => document.querySelector('button')?.click());
  expect(asksHere()).toBe(false);
});
