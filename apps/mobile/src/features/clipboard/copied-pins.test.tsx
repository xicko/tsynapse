import type { Clip, PinnedClip } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { setStringAsync } from 'expo-clipboard';

import { keptQueries } from '@/saved/kept-queries';
import { storage, storageKeys } from '@/storage/storage';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, json, problem } from '@/testing/fake-hub';
import { undoRemoval, untilRemoved } from '@/testing/removal';
import { renderWithHub } from '@/testing/render-with-hub';

import { CopiedScreen } from './copied-screen';
import { clipKeys } from './keys';

jest.mock('expo-clipboard', () => ({
  isPasteButtonAvailable: false,
  setStringAsync: jest.fn(() => Promise.resolve(true)),
}));

const hub = installFakeHub();
const from = { deviceId: 'desk', deviceName: 'desk' };
let clips: Clip[] = [];
let pins: PinnedClip[] = [];
let isShared = true;

const at = (minutes: number) => new Date(Date.now() + minutes * 60_000).toISOString();

const copied = (id: string, part: Partial<Clip> = {}): Clip => ({
  id,
  text: `Text ${id}`,
  copiedAt: at(-1),
  expiresAt: at(60),
  ...from,
  ...part,
});

const pinned = (id: string, text: string): PinnedClip => ({ id, text, pinnedAt: at(-1), ...from });

const row = (name: RegExp) => screen.findByRole('button', { name });
const choose = async (name: RegExp, action: string) => {
  fireEvent(await row(name), 'longPress');
  fireEvent.press(await screen.findByRole('button', { name: action }));
};

beforeEach(() => {
  clips = [copied('1'), copied('2')];
  pins = [];
  isShared = true;
  storage.delete(storageKeys.pinsExplained);
  hub.answer('get', '/devices', { items: [createDevice({ id: 'desk', displayName: 'Desk' })] });
  hub.answer('get', '/settings', () => ({
    alertsEnabled: true,
    wakeEnabled: true,
    clipboardShared: isShared,
    updatedAt: at(0),
  }));
  hub.answer('get', '/clips', () => ({ items: clips }));
  hub.answer('get', '/clips/pins', () => ({ items: pins }));
  hub.respond('post', '/clips/{clipId}/pin', ({ path }) => {
    const clip = clips.find(({ id }) => path.includes(`/${id}/`));
    pins = [pinned(`pin-${clip?.id}`, clip?.text ?? ''), ...pins];
    return json(201, pins[0]);
  });
  hub.respond('delete', '/clips/pins/{pinId}', ({ path }) => {
    pins = pins.filter(({ id }) => !path.endsWith(`/${id}`));
    return json(204, undefined);
  });
});

test('says once that a pinned text is kept, and lists it above the others', async () => {
  renderWithHub(hub, <CopiedScreen />);
  await choose(/^Text 2/, 'Pin');
  expect(await screen.findByText(/in the backups too/)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Cancel' }));
  await waitFor(() => expect(screen.queryByText(/in the backups too/)).not.toBeOnTheScreen());
  expect(pins).toEqual([]);

  await choose(/^Text 2/, 'Pin');
  fireEvent.press(await screen.findByRole('button', { name: 'Pin it' }));
  expect(await screen.findByText('Pinned')).toBeOnTheScreen();
  const [first, second, ...others] = screen.getAllByText(/^Text \d$/);
  expect(first).toHaveTextContent('Text 2');
  expect(second).toHaveTextContent('Text 1');
  expect(others).toEqual([]);

  await choose(/^Text 1/, 'Pin');
  await waitFor(() => expect(pins).toHaveLength(2));
});

test('a secret has no pin to press', async () => {
  clips = [copied('1', { text: 'secret 482913', sensitive: true })];
  renderWithHub(hub, <CopiedScreen />);
  fireEvent(await row(/^Hidden text/), 'longPress');
  expect(await screen.findByRole('button', { name: 'Show' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Pin' })).not.toBeOnTheScreen();
});

test('an older hub without pins offers none', async () => {
  hub.respond('get', '/clips/pins', () => problem(404));
  renderWithHub(hub, <CopiedScreen />);
  fireEvent(await row(/^Text 1/), 'longPress');
  expect(await screen.findByRole('button', { name: 'Delete' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Pin' })).not.toBeOnTheScreen();
});

test('does not say that nothing is here when the pinned texts did not load', async () => {
  clips = [];
  hub.fail('get', '/clips/pins', 500);
  renderWithHub(hub, <CopiedScreen />);
  expect(await screen.findByText('No other texts')).toBeOnTheScreen();
  expect(screen.queryByText('Nothing here yet')).not.toBeOnTheScreen();
});

test('pinned texts are copied and removed also while nothing is shared', async () => {
  isShared = false;
  pins = [pinned('a', 'Kept text')];
  renderWithHub(hub, <CopiedScreen />);
  fireEvent.press(await row(/^Kept text, Desk/));
  await waitFor(() => expect(setStringAsync).toHaveBeenCalledWith('Kept text', {}));
  jest.useFakeTimers();
  await choose(/^Kept text/, 'Remove the pin');
  await undoRemoval();
  expect(screen.getByText('Kept text')).toBeOnTheScreen();
  expect(pins).toHaveLength(1);
  await choose(/^Kept text/, 'Remove the pin');
  await untilRemoved();
  expect(screen.queryByText('Kept text')).toBeNull();
  await waitFor(() => expect(pins).toEqual([]));
  jest.useRealTimers();
});

test('pinned texts are never kept in the storage of the phone', () => {
  const kept = [...keptQueries.values()].map(([first]) => first);
  expect(kept).not.toContain(clipKeys.pins[0]);
});
