import type { Clip, PinnedClip } from '@tsynapse/api';
import { MenuHost } from '@tsynapse/ui';

import type * as ClipQueries from '@/features/clipboard/clip-queries';
import { useDesktopStore } from '@/desktop/desktop-store';
import { findShell } from '@/desktop/shell';
import { storage } from '@/storage/storage';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';
import type * as FakeShell from '@/testing/fake-shell';
import { installFakeShell } from '@/testing/fake-shell';

import { PanelList } from './panel-list.web';

const mockLoad = jest.fn<Promise<ArrayBuffer>, [unknown, string, AbortSignal]>();
const mockLists: { clips: Clip[]; pins: PinnedClip[] } = { clips: [], pins: [] };
const mockPin = jest.fn<unknown, [Clip]>();
const mockUnpin = jest.fn();
const mockDelete = jest.fn();
const mockDeleteAll = jest.fn();
const mockRefetch = jest.fn(() => Promise.resolve());

jest.mock('@/desktop/shell', () => jest.requireActual<typeof FakeShell>('@/testing/fake-shell'));
jest.mock('@/hub/hub-session', () => ({ useHub: () => ({ api: {} }) }));
jest.mock('@/hub/use-hub-address', () => ({ useHubAddress: () => 'http://hub.test' }));
jest.mock('@/features/clipboard/load-picture', () => ({
  loadPicture: (...asked: [unknown, string, AbortSignal]) => mockLoad(...asked),
}));
jest.mock('@/queries/use-tailnet-devices', () => ({ useTailnetDevices: () => ({ devices: [] }) }));
jest.mock('@/features/clipboard/clip-queries', () => ({
  ...jest.requireActual<typeof ClipQueries>('@/features/clipboard/clip-queries'),
  useClips: () => ({ data: mockLists.clips, hasNextPage: false, refetch: mockRefetch }),
  useDeleteClip: () => mockDelete,
  useDeleteClips: () => ({ mutate: mockDeleteAll }),
}));
jest.mock('@/features/clipboard/pin-queries', () => ({
  usePins: () => ({ data: mockLists.pins, isOffered: true, refetch: mockRefetch }),
  usePin: () => ({ mutate: mockPin }),
  useUnpin: () => mockUnpin,
}));

const shell = installFakeShell();
const from = { deviceId: 'desk', deviceName: 'Desk' };
const inOneHour = () => new Date(Date.now() + 3_600_000).toISOString();
const clip = (id: string, text: string, part: Partial<Clip> = {}): Clip => ({
  id,
  text,
  copiedAt: new Date().toISOString(),
  expiresAt: inOneHour(),
  ...from,
  ...part,
});

function Drawn() {
  const state = useDesktopStore((store) => store.state);
  const found = findShell();
  return found && state ? (
    <>
      <PanelList shell={found} state={state} withPictures />
      <MenuHost />
    </>
  ) : null;
}

const field = () => document.querySelector('input') as HTMLInputElement;
const options = () => [...document.querySelectorAll('[role=option]')];
const chosen = () => document.querySelector('[role=option][aria-selected=true]')?.textContent;
const button = (name: string) =>
  [...document.querySelectorAll<HTMLElement>('button, [role=button]')].find(
    ({ textContent }) => textContent === name,
  );
const press = (key: string, held: KeyboardEventInit = {}, code = key) =>
  doing(() => {
    const event = { key, code, bubbles: true, cancelable: true, ...held };
    (document.activeElement ?? window).dispatchEvent(new KeyboardEvent('keydown', event));
  });
const type = (text: string) =>
  doing(() => {
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(field(), text);
    field().dispatchEvent(new Event('input', { bubbles: true }));
  });
async function isGone(text: string) {
  for (let look = 0; look < 20 && document.body.textContent.includes(text); look += 1) {
    await doing(() => undefined);
  }
  expect(document.body.textContent).not.toContain(text);
}
async function showPicture() {
  const picture = {
    mediaType: 'image/png',
    sizeBytes: 1_200_000,
    width: 1200,
    height: 800,
  } as const;
  mockLists.clips = [clip('4', '', { picture }), ...mockLists.clips];
  await shell.show({ paste: false });
}
const taken = () => shell.calls.takeText.mock.lastCall?.[0];

let remove: () => Promise<void>;

beforeEach(async () => {
  for (const mock of [mockPin, mockUnpin, mockDelete, mockDeleteAll]) mock.mockReset();
  storage.clearAll();
  jest.spyOn(navigator, 'userAgent', 'get').mockReturnValue('Macintosh');
  mockLists.pins = [{ id: 'p1', text: 'Pinned', pinnedAt: inOneHour(), ...from }];
  mockLists.clips = [
    clip('1', 'Newest'),
    clip('2', 'secret 482913', { sensitive: true }),
    clip('3', 'Buy milk'),
  ];
  remove = await drawInBrowser(<Drawn />, 380, 520);
  await shell.show({ hub: 'http://hub.test' });
  await doing(() => undefined);
});

afterEach(async () => {
  await remove();
  jest.restoreAllMocks();
});

test('Enter takes the newest text, also with pins above it', async () => {
  expect(document.activeElement).toBe(field());
  expect(options()).toHaveLength(4);
  await press('Enter');
  expect(taken()).toEqual({ text: 'Newest', secondsLeft: null });
});

test('the arrows choose, a number takes, and a secret keeps its time', async () => {
  await press('ArrowUp');
  expect(chosen()).toContain('Pinned');
  await press('ArrowUp');
  expect(chosen()).toContain('Pinned');
  await press('3', { metaKey: true }, 'Digit3');
  expect(taken()?.text).toBe('secret 482913');
  expect(taken()?.secondsLeft).toBeGreaterThan(3000);
  expect(document.body.textContent).not.toContain('482913');
});

test('a held Enter takes once, and the next opening takes again', async () => {
  await press('Enter');
  await press('Enter', { repeat: true });
  expect(shell.calls.takeText).toHaveBeenCalledTimes(1);
  await doing(() => window.dispatchEvent(new Event('blur')));
  await doing(() => window.dispatchEvent(new Event('focus')));
  await press('Enter', { repeat: true });
  expect(shell.calls.takeText).toHaveBeenCalledTimes(2);
});

test('the footer says what Enter does, and a secret is only copied', async () => {
  const does = (word: string) => document.body.textContent.includes(`↵ ${word}`);
  expect(does('Copy')).toBe(true);
  await shell.show({ paste: true, pastesNow: true });
  expect(does('Paste')).toBe(true);
  await press('ArrowDown');
  expect(chosen()).toContain('••••');
  expect(does('Copy')).toBe(true);
  await press('ArrowDown');
  expect(does('Paste')).toBe(true);
});

test('only a pointer that moves chooses a row', async () => {
  const pointAt = (row: number, screenX: number) =>
    doing(() => {
      const event = { bubbles: true, screenX, screenY: 300 };
      options()[row]?.dispatchEvent(new MouseEvent('mousemove', event));
    });
  await pointAt(3, 200);
  await pointAt(3, 200);
  expect(chosen()).toContain('Newest');
  await pointAt(3, 201);
  expect(chosen()).toContain('Buy milk');
  await doing(() => window.dispatchEvent(new Event('blur')));
  await pointAt(3, 260);
  expect(chosen()).toContain('Newest');
});

test('typing searches, and leaving the window forgets what was typed', async () => {
  await type('milk');
  expect(options()).toHaveLength(1);
  await press('Enter');
  expect(taken()?.text).toBe('Buy milk');
  await type('nothing like it');
  expect(document.body.textContent).toContain('Nothing found');
  await doing(() => window.dispatchEvent(new Event('blur')));
  expect(field().value).toBe('');
  expect(chosen()).toContain('Newest');
});

test('the first pin asks once, and a secret cannot be pinned', async () => {
  await press('π', { altKey: true }, 'KeyP');
  expect(mockPin).not.toHaveBeenCalled();
  expect(document.body.textContent).toContain('and in its backups');
  expect(document.activeElement).toBe(button('Pin it'));
  await press('Escape');
  await isGone('and in its backups');
  expect(shell.calls.hidePanel).not.toHaveBeenCalled();
  await press('π', { altKey: true }, 'KeyP');
  await doing(() => button('Pin it')?.click());
  expect(mockPin).toHaveBeenCalledTimes(1);
  await press('ArrowDown');
  await press('π', { altKey: true }, 'KeyP');
  expect(mockPin).toHaveBeenCalledTimes(1);
  await press('ArrowDown');
  await press('π', { altKey: true }, 'KeyP');
  expect(mockPin.mock.lastCall?.[0].id).toBe('3');
});

test('before everything goes, the keyboard starts on Cancel', async () => {
  const ask = async () => {
    await doing(() => document.querySelector<HTMLElement>('button[aria-label="More"]')?.click());
    const entries = [...document.querySelectorAll<HTMLElement>('[role=menuitem]')];
    await doing(() => entries.find(({ textContent }) => textContent === 'Clear…')?.click());
  };
  await ask();
  expect(document.activeElement).toBe(button('Cancel'));
  await press('Enter');
  expect(mockDeleteAll).not.toHaveBeenCalled();
  await press('Escape');
  await isGone('that is not pinned');
  expect(document.activeElement).toBe(field());
  expect(shell.calls.hidePanel).not.toHaveBeenCalled();
  await ask();
  await doing(() => button('Delete')?.click());
  expect(mockDeleteAll).toHaveBeenCalledTimes(1);
  expect(taken()).toBeUndefined();
});

test('a text is deleted with the keys, but not by a held key or while somebody corrects the search', async () => {
  await press('Backspace', { altKey: true });
  expect(mockDelete).toHaveBeenLastCalledWith('1');
  await press('Backspace', { altKey: true, repeat: true });
  expect(mockDelete).toHaveBeenCalledTimes(1);
  await type('milk');
  await press('Backspace', { altKey: true });
  expect(mockDelete).toHaveBeenCalledTimes(1);
});

test('Esc leaves, and a pause is shown on top', async () => {
  await shell.show({ clipboard: false });
  await doing(() => button('Go on')?.click());
  expect(shell.calls.setClipboard).toHaveBeenCalledWith(true);
  await press('Escape');
  expect(shell.calls.hidePanel).toHaveBeenCalled();
});

test('Enter loads a picture and gives it to the app, and a picture cannot be pinned', async () => {
  const bytes = new ArrayBuffer(8);
  const loaded = Promise.withResolvers<ArrayBuffer>();
  mockLoad.mockReturnValue(loaded.promise);
  await showPicture();
  expect(chosen()).toContain('Picture, 1.2 MB');
  await press('π', { altKey: true }, 'KeyP');
  expect(document.body.textContent).not.toContain('and in its backups');
  expect(document.body.textContent).not.toContain('P Pin');
  await press('ArrowDown');
  expect(document.body.textContent).toContain('P Pin');
  await press('ArrowUp');
  await press('Enter');
  expect(chosen()).toContain('Loading…');
  expect(mockLoad.mock.lastCall?.[1]).toBe('4');
  await doing(() => loaded.resolve(bytes));
  expect(shell.calls.takePicture).toHaveBeenCalledWith(bytes);
  expect(shell.calls.takeText).not.toHaveBeenCalled();
});

test('a picture that still loads when the window is left goes nowhere', async () => {
  const loaded = Promise.withResolvers<ArrayBuffer>();
  mockLoad.mockReturnValue(loaded.promise);
  await showPicture();
  await press('Enter');
  await doing(() => window.dispatchEvent(new Event('blur')));
  expect(mockLoad.mock.lastCall?.[2].aborted).toBe(true);
  await doing(() => loaded.resolve(new ArrayBuffer(8)));
  expect(shell.calls.takePicture).not.toHaveBeenCalled();
  expect(document.body.textContent).not.toContain('That did not work');
});

test('a text that was held back says so, and goes out only after a press', async () => {
  await shell.show({ kept: { id: 'k1', kind: 'code', since: Date.now() } });
  const said = [...document.querySelectorAll('[role=status]')].map((part) => part.textContent);
  expect(said).toContain('Not sent, because it looks like a one-time code');
  expect(shell.calls.sendKept).not.toHaveBeenCalled();
  await doing(() => button('Send this one')?.click());
  expect(shell.calls.sendKept.mock.calls).toEqual([['k1']]);
});
