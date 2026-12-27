import type { Clip, Settings } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { holdsTypedText } from '@tsynapse/ui';
import { getStringAsync, setStringAsync } from 'expo-clipboard';

import { keptQueries } from '@/saved/kept-queries';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, json, problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { untilRemoved } from '@/testing/removal';
import { renderWithHub } from '@/testing/render-with-hub';

import { CopiedScreen } from './copied-screen';
import { clipKeys } from './keys';

jest.mock('expo-clipboard', () => ({
  isPasteButtonAvailable: false,
  getStringAsync: jest.fn(() => Promise.resolve('')),
  setStringAsync: jest.fn(() => Promise.resolve(true)),
}));

const hub = installFakeHub();
const minute = 60_000;
let clips: Clip[] = [];
let settings: Partial<Settings> = {};

const from = (milliseconds: number) => new Date(Date.now() + milliseconds).toISOString();

const copied = (id: string, part: Partial<Clip> = {}): Clip => ({
  id,
  text: `Text ${id}`,
  deviceId: 'desk',
  deviceName: 'desk',
  copiedAt: from(-minute),
  expiresAt: from(60 * minute),
  ...part,
});

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const field = () => screen.getByLabelText('Text for your devices');
const sent = () => hub.requests.filter(({ method }) => method === 'POST').map(({ body }) => body);

beforeEach(() => {
  clips = [];
  settings = { clipboardShared: true };
  jest.mocked(setStringAsync).mockClear();
  hub.answer('get', '/devices', {
    items: [createDevice({ id: 'desk', displayName: 'Desk by the window' })],
  });
  hub.answer('get', '/settings', () => ({
    alertsEnabled: true,
    wakeEnabled: true,
    updatedAt: from(0),
    ...settings,
  }));
  hub.answer('get', '/clips', () => ({ items: clips }));
  hub.answer('get', '/clips/pins', { items: [] });
  hub.answer('patch', '/settings', ({ body }) => {
    settings = { ...settings, ...(body as Partial<Settings>) };
    return { alertsEnabled: true, wakeEnabled: true, updatedAt: from(0), ...settings };
  });
  hub.respond('post', '/clips', ({ body }) => {
    const { text, sensitive } = body as Pick<Clip, 'text' | 'sensitive'>;
    if (text.startsWith('secret') && !sensitive) {
      return problem(422, {
        type: 'urn:tsynapse:clip-held',
        errors: [{ location: 'body.text', message: 'code' }],
      });
    }
    clips = [copied(String(clips.length + 1), { text, sensitive: sensitive ?? false }), ...clips];
    return json(201, clips[0]);
  });
});

test('says what it does and asks for nothing until it is turned on', async () => {
  settings = { clipboardShared: false };
  renderWithHub(hub, <CopiedScreen />);
  expect(await screen.findByText('One clipboard for all your devices')).toBeOnTheScreen();
  expect(hub.countOf('get', '/clips')).toBe(0);
  fireEvent.press(screen.getByRole('switch', { name: 'Share what I copy' }));
  expect(await screen.findByText('Nothing here yet')).toBeOnTheScreen();
  expect(settings.clipboardShared).toBe(true);
});

test('says that an older hub needs an update', async () => {
  settings = {};
  renderWithHub(hub, <CopiedScreen />);
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
});

test('shows what other devices copied, and a press takes it', async () => {
  clips = [copied('1')];
  renderWithHub(hub, <CopiedScreen />);
  fireEvent.press(await screen.findByRole('button', { name: /^Text 1, Desk by the window/ }));
  await waitFor(() => expect(setStringAsync).toHaveBeenCalledWith('Text 1', {}));
  await hub.connect();
  clips = [copied('2'), ...clips];
  hub.publish({ type: 'clipboard.updated', data: undefined });
  expect(await screen.findByText('Text 2')).toBeOnTheScreen();
});

test('hides a secret, marks its copy as one, and drops what is too old', async () => {
  clips = [
    copied('1', { text: 'secret 482913', sensitive: true }),
    copied('2', { expiresAt: from(-1) }),
  ];
  renderWithHub(hub, <CopiedScreen />);
  const row = await screen.findByRole('button', { name: /^Hidden text, .*gone in/ });
  expect(screen.queryByText(/482913/)).not.toBeOnTheScreen();
  expect(screen.queryByText('Text 2')).not.toBeOnTheScreen();
  fireEvent.press(row);
  await waitFor(() =>
    expect(setStringAsync).toHaveBeenCalledWith(
      'secret 482913',
      expect.objectContaining({ android: { isSensitive: true } }),
    ),
  );
});

test('sends a typed text and what was copied on this phone', async () => {
  renderWithHub(hub, <CopiedScreen />);
  await screen.findByText('Nothing here yet');
  fireEvent.changeText(field(), 'See you at six');
  fireEvent.press(button('Send'));
  expect(await screen.findByText('See you at six')).toBeOnTheScreen();
  await waitFor(() => expect(field()).toHaveProp('value', ''));
  jest.mocked(getStringAsync).mockResolvedValueOnce('from the phone');
  fireEvent.press(button('Send what I copied here'));
  expect(await screen.findByText('from the phone')).toBeOnTheScreen();
  expect(sent()).toEqual([
    { text: 'See you at six', sensitive: false },
    { text: 'from the phone', sensitive: false },
  ]);
});

test('the fields scroll away with the list, and stay while a search is loading', async () => {
  clips = [copied('1')];
  renderWithHub(hub, <CopiedScreen />);
  await screen.findByText('Text 1');
  const list = within(screen.getByTestId('query-list'));
  expect(list.getByLabelText('Text for your devices')).toBeOnTheScreen();
  expect(list.getByRole('switch', { name: 'Share what I copy' })).toBeOnTheScreen();
  const slow = createGate();
  hub.answer('get', '/clips', async () => {
    await slow.pass();
    return { items: [] };
  });
  expect(holdsTypedText()).toBe(false);
  fireEvent.changeText(field(), 'not sent yet');
  expect(holdsTypedText()).toBe(true);
  fireEvent.changeText(list.getByLabelText('Search'), 'nowhere');
  expect(await screen.findByLabelText('Loading what you copied…')).toBeOnTheScreen();
  expect(field()).toHaveProp('value', 'not sent yet');
  expect(list.getByLabelText('Search')).toHaveProp('value', 'nowhere');
  slow.open();
  expect(await screen.findByText('Nothing found')).toBeOnTheScreen();
});

test('a secret is sent only after a second yes', async () => {
  renderWithHub(hub, <CopiedScreen />);
  await screen.findByText('Nothing here yet');
  fireEvent.changeText(field(), 'secret 482913');
  fireEvent.press(button('Send'));
  expect(await screen.findByText('This looks like a one-time code')).toBeOnTheScreen();
  fireEvent.press(button('Cancel'));
  await waitFor(() =>
    expect(screen.queryByText('This looks like a one-time code')).not.toBeOnTheScreen(),
  );
  expect(field()).toHaveProp('value', 'secret 482913');
  expect(clips).toEqual([]);
  fireEvent.press(button('Send'));
  fireEvent.press(await screen.findByRole('button', { name: 'Send this one' }));
  expect(await screen.findByRole('button', { name: /^Hidden text/ })).toBeOnTheScreen();
  expect(clips[0]?.sensitive).toBe(true);
});

test('deletes one text and all of them', async () => {
  jest.useFakeTimers();
  clips = [copied('1'), copied('2'), copied('3')];
  hub.respond('delete', '/clips/{clipId}', ({ path }) => {
    clips = clips.filter(({ id }) => !path.endsWith(`/${id}`));
    return json(204, undefined);
  });
  hub.respond('delete', '/clips', () => {
    clips = [];
    return json(204, undefined);
  });
  renderWithHub(hub, <CopiedScreen />);
  fireEvent(await screen.findByRole('button', { name: /^Text 2/ }), 'longPress');
  fireEvent.press(await screen.findByRole('button', { name: 'Delete' }));
  await screen.findByText('Copied text deleted');
  expect(screen.queryByText('Text 2')).toBeNull();
  expect(screen.getByText('Text 1')).toBeOnTheScreen();
  expect(clips).toHaveLength(3);
  await untilRemoved();
  expect(clips).toHaveLength(2);
  expect(screen.queryByText('Text 2')).toBeNull();
  fireEvent.press(button('Delete all'));
  fireEvent.press(await screen.findByRole('button', { name: 'Delete' }));
  expect(await screen.findByText('Nothing here yet')).toBeOnTheScreen();
  jest.useRealTimers();
});

test('is never kept in the storage of the phone', () => {
  const kept = [...keptQueries.values()].map(([first]) => first);
  expect(kept).not.toContain(clipKeys.lists[0]);
});
