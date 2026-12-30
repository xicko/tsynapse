import { changeSize } from '@/desktop/size';
import { goTo } from '@/navigation/places';
import { storage, storageKeys } from '@/storage/storage';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { AppShortcuts } from './app-shortcuts';
import { useOneKeyStore } from './one-key-store';

const mockShow = jest.fn();
const mockApp = { here: false };
const mockTerminal = jest.fn();

jest.mock('expo-router', () => ({ usePathname: () => '/devices' }));
jest.mock('@/sheets/open-sheet', () => ({ openSheet: (id: string) => mockShow(id) as unknown }));
jest.mock('@/navigation/places', () => ({
  ownPages: [{ name: 'settings', title: 'Settings' }],
  goTo: jest.fn(),
}));
jest.mock('@/desktop/size', () => ({ changeSize: jest.fn() }));
jest.mock('@/features/terminals/use-next-terminal', () => ({
  useNextTerminal: () => mockTerminal,
}));
jest.mock('@/desktop/shell', () => ({ findShell: () => (mockApp.here ? {} : undefined) }));

const open = jest.mocked(goTo);

async function press(key: string, keys: KeyboardEventInit = {}, target: Element = document.body) {
  const event = new KeyboardEvent('keydown', { key, ...keys, bubbles: true, cancelable: true });
  await doing(() => target.dispatchEvent(event));
}

const draw = () =>
  drawInBrowser(
    <>
      <input role="searchbox" aria-label="Hidden" />
      <input role="searchbox" aria-label="Search files" />
      <AppShortcuts />
    </>,
  );

const field = (label: string) =>
  document.querySelector<HTMLInputElement>(`[aria-label="${label}"]`) ?? document.body;

beforeEach(() => {
  mockApp.here = false;
  mockShow.mockReset().mockResolvedValue(undefined);
  open.mockReset();
  jest.mocked(changeSize).mockReset();
  mockTerminal.mockReset().mockResolvedValue(undefined);
  jest.spyOn(Element.prototype, 'getClientRects').mockImplementation(function rects(this: Element) {
    const shown = this.getAttribute('aria-label') === 'Search files';
    return (shown ? [new DOMRect()] : []) as unknown as DOMRectList;
  });
});

afterEach(() => jest.restoreAllMocks());

test('a slash goes to the search field in view, and is a letter while something is typed', async () => {
  const remove = await draw();
  await press('/');
  expect(document.activeElement).toBe(field('Search files'));
  field('Hidden').focus();
  await press('/', {}, field('Hidden'));
  expect(document.activeElement).toBe(field('Hidden'));
  await remove();
});

test('a question mark lists the shortcuts', async () => {
  const remove = await draw();
  await press('?', { shiftKey: true });
  await press('?', { shiftKey: true }, field('Search files'));
  expect(mockShow.mock.calls).toEqual([['shortcuts-sheet']]);
  await remove();
});

test('the numbers open the pages in the desktop app and stay with a browser', async () => {
  const removeBrowser = await draw();
  await press('2', { ctrlKey: true });
  expect(open).not.toHaveBeenCalled();
  await removeBrowser();
  mockApp.here = true;
  const remove = await draw();
  await press('2', { ctrlKey: true });
  await press('8', { ctrlKey: true });
  await press(',', { ctrlKey: true });
  expect(open.mock.calls.map(([name]) => name)).toEqual(['notifications', 'copied', 'settings']);
  await remove();
});

test('the size and a new terminal have keys in the desktop app, and a browser keeps its own', async () => {
  const removeBrowser = await draw();
  await press('+', { ctrlKey: true });
  await press('t', { ctrlKey: true });
  await removeBrowser();
  expect(changeSize).not.toHaveBeenCalled();
  expect(mockTerminal).not.toHaveBeenCalled();
  mockApp.here = true;
  const remove = await draw();
  await press('+', { ctrlKey: true, shiftKey: true });
  await press('=', { ctrlKey: true });
  await press('-', { ctrlKey: true });
  await press('0', { ctrlKey: true });
  await press('-');
  await press('_', { ctrlKey: true, shiftKey: true });
  await press('+', { ctrlKey: true, altKey: true });
  expect(jest.mocked(changeSize).mock.calls).toEqual([
    ['bigger'],
    ['bigger'],
    ['smaller'],
    ['usual size'],
  ]);
  await press('t', { ctrlKey: true });
  expect(mockTerminal).toHaveBeenCalledTimes(1);
  await remove();
});

test('a key alone does nothing after it was turned off, and works again after', async () => {
  const remove = await draw();
  await doing(() => useOneKeyStore.getState().setOn(false));
  await press('/');
  await press('?', { shiftKey: true });
  expect(document.activeElement).toBe(document.body);
  expect(mockShow).not.toHaveBeenCalled();
  expect(storage.getBoolean(storageKeys.shortcutsWithOneKey)).toBe(false);
  await doing(() => useOneKeyStore.getState().setOn(true));
  await press('/');
  expect(document.activeElement).toBe(field('Search files'));
  await remove();
});

const opened = () => open.mock.calls.map(([name]) => name);

test('in a browser g and a letter open a page, also with Mongolian letters', async () => {
  const remove = await draw();
  await press('g');
  await press('a');
  await press('п', { code: 'KeyG' });
  await press('ш', { code: 'KeyF' });
  await press('g');
  await press(',');
  expect(opened()).toEqual(['agents', 'storage', 'settings']);
  await press('a');
  expect(open).toHaveBeenCalledTimes(3);
  await remove();
});

test('g waits only a moment, and not while something is typed or open', async () => {
  const clock = jest.spyOn(Date, 'now').mockReturnValue(10_000);
  const remove = await draw();
  await press('g');
  clock.mockReturnValue(12_000);
  await press('a');
  await press('g', {}, field('Search files'));
  await press('a');
  await press('g');
  await press('a', {}, field('Search files'));
  await press('g', { ctrlKey: true });
  await press('a');
  const sheet = document.body.appendChild(document.createElement('div'));
  sheet.setAttribute('role', 'dialog');
  await press('g');
  await press('a');
  sheet.remove();
  await doing(() => useOneKeyStore.getState().setOn(false));
  await press('g');
  await press('a');
  expect(open).not.toHaveBeenCalled();
  await doing(() => useOneKeyStore.getState().setOn(true));
  await remove();
  mockApp.here = true;
  const removeApp = await draw();
  await press('g');
  await press('a');
  expect(open).not.toHaveBeenCalled();
  await removeApp();
});

test('the list opens with a held key, too, and with the place of the question mark', async () => {
  const remove = await draw();
  await press('/', { ctrlKey: true });
  await press('ю', { ctrlKey: true, code: 'Slash' });
  await press('Ю', { shiftKey: true, code: 'Slash' });
  await press('?', { code: 'Digit0' });
  expect(mockShow).toHaveBeenCalledTimes(4);
  await press('/', { ctrlKey: true }, field('Search files'));
  expect(mockShow).toHaveBeenCalledTimes(4);
  await press('ю', { code: 'Slash' });
  expect(document.activeElement).toBe(field('Search files'));
  await remove();
});

test('signs above the numbers of a Mongolian keyboard do one thing only', async () => {
  mockApp.here = true;
  const remove = await draw();
  await press('-', { ctrlKey: true, code: 'Digit2' });
  await press(',', { ctrlKey: true, code: 'Digit8' });
  await press('ь', { ctrlKey: true, code: 'Comma' });
  expect(opened()).toEqual(['notifications', 'copied', 'settings']);
  expect(changeSize).not.toHaveBeenCalled();
  await press('щ', { ctrlKey: true, code: 'Equal' });
  await press('е', { ctrlKey: true, code: 'Minus' });
  await press('?', { ctrlKey: true, code: 'Digit0' });
  expect(jest.mocked(changeSize).mock.calls).toEqual([['bigger'], ['smaller'], ['usual size']]);
  await remove();
});

test.each([
  ['Windows', { altKey: true }, 'ArrowLeft', 'ArrowRight', [-1, 1]],
  ['Macintosh', { metaKey: true }, 'ArrowLeft', ']', [1]],
])('on %s the app goes back and forward', async (system, held, back, forward, steps) => {
  jest.spyOn(navigator, 'userAgent', 'get').mockReturnValue(system);
  const go = jest.spyOn(window.history, 'go').mockReturnValue();
  const removeBrowser = await draw();
  await press(forward, held);
  await removeBrowser();
  expect(go).not.toHaveBeenCalled();
  mockApp.here = true;
  const remove = await draw();
  await press(back, held);
  await press(forward, held);
  await press(forward, held, field('Search files'));
  await press(forward, { ...held, shiftKey: true });
  await press(forward);
  expect(go.mock.calls.map(([step]) => step)).toEqual(steps);
  await remove();
});
