import { changeSize } from '@/desktop/size';
import { goTo } from '@/navigation/places';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { AppShortcuts } from './app-shortcuts';

const mockShow = jest.fn();
const mockApp = { here: false };
const mockTerminal = jest.fn();

jest.mock('expo-router', () => ({ usePathname: () => '/devices' }));
jest.mock('@tsynapse/ui/sheets', () => ({
  getSheetStack: () => [],
  SheetManager: { show: (id: string) => mockShow(id) as unknown },
}));
jest.mock('@/navigation/places', () => ({ goTo: jest.fn() }));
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
