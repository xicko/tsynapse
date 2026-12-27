import type { Note } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';
import { setStringAsync } from 'expo-clipboard';
import { Linking } from 'react-native';

import { savedDrafts, useDraftStore } from '@/drafts/draft-store';
import { addToDraft, keepKeyOfDraft } from '@/drafts/use-draft';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { paintedText } from '@/testing/painted-text';
import { undoRemoval, untilRemoved } from '@/testing/removal';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';
import { useThemeStore } from '@/theme/theme-store';

import { NotesScreen } from './notes-screen';
import { savedWaiting, useWaitingStore } from './waiting/waiting-store';

jest.mock('expo-router', () => ({
  ...jest.requireActual<object>('expo-router'),
  useIsFocused: () => true,
  useFocusEffect: () => undefined,
}));
jest.mock('expo-clipboard', () => ({ setStringAsync: jest.fn(() => Promise.resolve(true)) }));

const hub = installFakeHub();
const pageSize = 2;
let stored: Note[] = [];

const written = (id: string, part: Partial<Note> = {}): Note => ({
  id,
  body: `Note ${id}`,
  deviceId: 'phone',
  deviceName: 'my-phone.example.test',
  createdAt: '2026-01-02T03:04:05Z',
  ...part,
});

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const composer = () => screen.getByLabelText('Message');
const type = (text: string) => fireEvent.changeText(composer(), text);
const sent = () => hub.requests.filter(({ method }) => method === 'POST').map(({ body }) => body);
const bubbles = (name = /: /) => screen.queryAllByRole('button', { name });
const bubble = (text: string) => screen.getByRole('button', { name: new RegExp(`: ${text}$`) });
const shown = () =>
  bubbles(/: Note /).map(({ props }) => (props['aria-label'] as string).replace(/^.*?: /, ''));

async function chooseFor(text: string, action: string) {
  fireEvent(bubble(text), 'longPress');
  fireEvent.press(await screen.findByRole('button', { name: action }));
}
const list = () => screen.getByTestId('feed-list');

function pageOf({ query }: FakeRequest) {
  const { cursor } = query;
  const rest = stored.filter(({ id }) => cursor === undefined || id < cursor);
  const items = rest.slice(0, pageSize);
  return { items, ...(rest.length > pageSize ? { nextCursor: items.at(-1)?.id } : {}) };
}

function store({ body }: FakeRequest) {
  const note = written(String(stored.length + 1), body as Partial<Note>);
  stored = [note, ...stored];
  return note;
}

beforeEach(() => {
  jest.useFakeTimers();
  jest.mocked(setStringAsync).mockClear();
  stored = ['4', '3', '2', '1'].map((id) => written(id));
  hub.answer('get', '/devices', {
    items: [createDevice({ id: 'phone', displayName: 'Dr. Pocket', current: true })],
  });
  hub.answer('get', '/notes', pageOf);
  hub.answer('post', '/notes', store);
});

afterEach(() => jest.useRealTimers());

async function open() {
  renderWithHub(hub, <NotesScreen />);
  await screen.findByText('Note 4');
  await hub.connect();
}

test('shows the newest notes at the bottom and older ones on the way up', async () => {
  await open();
  expect(list()).toHaveProp('inverted', true);
  expect(shown()).toEqual(['Note 4', 'Note 3']);
  fireEvent(list(), 'endReached');
  await waitFor(() => expect(shown()).toEqual(['Note 4', 'Note 3', 'Note 2', 'Note 1']));
});

const loading = 'Loading messages…';
const pass = async (time: number) => {
  for (let passed = 0; passed < time; passed += 50) {
    await act(() => jest.advanceTimersByTimeAsync(50));
  }
};

function devicesComeAfter(gate: ReturnType<typeof createGate>) {
  hub.answer('get', '/devices', async () => {
    await gate.pass();
    return { items: [createDevice({ id: 'phone', displayName: 'Dr. Pocket', current: true })] };
  });
}

test('the messages wait a moment until it is known which of them are own', async () => {
  const gate = createGate();
  devicesComeAfter(gate);
  renderWithHub(hub, <NotesScreen />);
  await pass(200);
  expect(screen.getByText(loading)).toBeOnTheScreen();
  gate.open();
  await pass(100);
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
  expect(shown()).toEqual(['Note 4', 'Note 3']);
});

test('the messages do not wait longer than a moment for the devices', async () => {
  const gate = createGate();
  devicesComeAfter(gate);
  renderWithHub(hub, <NotesScreen />);
  await pass(500);
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
  expect(shown()).toEqual(['Note 4', 'Note 3']);
  gate.open();
  await pass(50);
});

test('the messages come when the devices fail, and nothing asks for them on and on', async () => {
  hub.fail('get', '/devices', 500);
  renderWithHub(hub, <NotesScreen />);
  await pass(500);
  expect(screen.queryByText(loading)).not.toBeOnTheScreen();
  expect(shown()).toEqual(['Note 4', 'Note 3']);
  const asked = () => hub.requests.filter(({ path }) => path === '/devices').length;
  const before = asked();
  await pass(1_000);
  expect(asked()).toBe(before);
});

test('invites to write when there are no notes, the right way up', async () => {
  stored = [];
  renderWithHub(hub, <NotesScreen />);
  expect(await screen.findByText('No messages yet')).toBeOnTheScreen();
  expect(list()).toHaveProp('inverted', false);
});

test('follows notes that other devices write and delete', async () => {
  await open();
  stored = [written('5'), ...stored];
  hub.publish({ type: 'note.created', data: { noteId: '5', deviceId: 'desk' } });
  expect(await screen.findByText('Note 5')).toBeOnTheScreen();
  hub.answer('get', '/notes', () => new Promise<never>(() => undefined));
  hub.publish({ type: 'note.deleted', data: { noteId: '4' } });
  await waitFor(() => expect(screen.queryByText('Note 4')).not.toBeOnTheScreen());
  expect(screen.getByText('Note 5')).toBeOnTheScreen();
});

test('tells the hub once which fresh notes of other devices were on the screen', async () => {
  const createdAt = new Date().toISOString();
  stored = [
    written('9', { createdAt }),
    written('8', { createdAt, deviceId: 'desk' }),
    written('7', { deviceId: 'desk' }),
  ];
  const told = jest.fn();
  hub.answer('post', '/devices/{deviceId}/read-messages', ({ body }) => void told(body));
  hub.answer('get', '/notes', () => ({ items: stored }));
  renderWithHub(hub, <NotesScreen />);
  await waitFor(() => expect(told).toHaveBeenCalledWith({ items: [{ key: 'note:8', id: '' }] }));
  await hub.connect();
  stored = [written('91', { createdAt, deviceId: 'desk' }), ...stored];
  hub.publish({ type: 'note.created', data: { noteId: '91', deviceId: 'desk' } });
  await waitFor(() =>
    expect(told).toHaveBeenLastCalledWith({ items: [{ key: 'note:91', id: '' }] }),
  );
  expect(told).toHaveBeenCalledTimes(2);
});

test('sends a note once, as it was typed, and empties the field', async () => {
  await open();
  type('Note\n  with spaces ');
  const send = button('Send');
  fireEvent.press(send);
  fireEvent.press(send);
  expect(await screen.findByText(/with spaces/)).toBeOnTheScreen();
  expect(sent()).toEqual([{ body: 'Note\n  with spaces ' }]);
  expect(composer()).toHaveProp('value', '');
});

test('empties the field at once and shows the note until the hub has it', async () => {
  await open();
  const sending = createGate();
  hub.answer('post', '/notes', async (request) => {
    await sending.pass();
    return store(request);
  });
  type('Note one');
  fireEvent.press(button('Send'));
  expect(composer()).toHaveProp('value', '');
  expect(screen.getByText('Sending…')).toBeOnTheScreen();
  expect(shown()).toEqual(['Note one', 'Note 4', 'Note 3']);
  type('Note two');
  await waitFor(() => expect(sending.wasReached()).toBe(true));
  sending.open();
  await waitFor(() => expect(screen.queryByText('Sending…')).not.toBeOnTheScreen());
  expect(screen.getAllByText('Note one')).toHaveLength(1);
  expect(composer()).toHaveProp('value', 'Note two');
});

test('does not send a blank note or one that is too long', async () => {
  await open();
  expect(button('Send')).toBeDisabled();
  type('  \n ');
  expect(button('Send')).toBeDisabled();
  type('😀'.repeat(20_000));
  expect(button('Send')).toBeEnabled();
  type('😀'.repeat(20_001));
  expect(button('Send')).toBeDisabled();
  expect(screen.getByRole('alert')).toHaveTextContent(/The limit is 20,000/);
  expect(sent()).toEqual([]);
});

test('shows why the hub refused a note, which can be edited or tried again', async () => {
  hub.fail('post', '/notes', 422, { detail: 'the note is blank' });
  await open();
  type('\u200b');
  fireEvent.press(button('Send'));
  expect(await screen.findByRole('alert')).toHaveTextContent('Not sent. the note is blank');
  type('more');
  fireEvent.press(button('Edit'));
  expect(composer()).toHaveProp('value', '\u200b\nmore');
  expect(screen.queryByRole('alert')).toBeNull();

  fireEvent.press(button('Send'));
  await screen.findByRole('alert');
  hub.answer('post', '/notes', store);
  fireEvent.press(button('Try again'));
  await waitFor(() => expect(savedWaiting()).toEqual([]));
  expect(stored[0]?.body).toBe('\u200b\nmore');
});

test('notes written without the hub go out in order when it is back, each once', async () => {
  await open();
  hub.reachable = false;
  for (const text of ['Note one', 'Note two', 'Note three']) {
    type(text);
    fireEvent.press(button('Send'));
  }
  expect(await screen.findAllByText('Waiting for the hub')).toHaveLength(1);
  expect(shown().slice(0, 3)).toEqual(['Note three', 'Note two', 'Note one']);
  hub.reachable = true;
  await hub.connect();
  await waitFor(() => expect(savedWaiting()).toEqual([]));
  expect(stored.map(({ body }) => body).slice(0, 3)).toEqual([
    'Note three',
    'Note two',
    'Note one',
  ]);
  await waitFor(() => expect(screen.queryByText('Waiting for the hub')).not.toBeOnTheScreen());
});

test('a note that waited while the app was closed is sent at the next start', async () => {
  await open();
  hub.reachable = false;
  type('Note for later');
  fireEvent.press(button('Send'));
  await screen.findByText('Waiting for the hub');
  screen.unmount();
  useWaitingStore.setState({ notes: savedWaiting(), away: false });
  hub.reachable = true;
  await open();
  await waitFor(() => expect(savedWaiting()).toEqual([]));
  expect(stored[0]?.body).toBe('Note for later');
});

test('a note whose answer got lost is sent again as the same one', async () => {
  await open();
  const keys: (string | null)[] = [];
  hub.respond('post', '/notes', (request) => {
    keys.push(request.headers.get('idempotency-key'));
    if (keys.length === 1) throw new TypeError('Network request failed');
    return Response.json(store(request));
  });
  type('Note once');
  fireEvent.press(button('Send'));
  await screen.findByText('Waiting for the hub');
  await hub.connect();
  await waitFor(() => expect(savedWaiting()).toEqual([]));
  expect(keys).toHaveLength(2);
  expect(keys[0]).toMatch(/^[0-9A-Za-z_-]{8,64}$/);
  expect(keys[1]).toBe(keys[0]);
});

test('a reply that the notification could not send goes out as the same one', async () => {
  addToDraft(hub.url, 'note', 'On my way');
  keepKeyOfDraft(hub.url, 'note', 'On my way', { key: 'sent-before', to: '' });
  await open();
  const keys: (string | null)[] = [];
  hub.respond('post', '/notes', (request) => {
    keys.push(request.headers.get('idempotency-key'));
    return Response.json(store(request));
  });
  fireEvent.press(button('Send'));
  await waitFor(() => expect(savedWaiting()).toEqual([]));
  expect(keys).toEqual(['sent-before']);
});

test('a discarded note that waits can be brought back in its place', async () => {
  await open();
  hub.reachable = false;
  type('Note to forget');
  fireEvent.press(button('Send'));
  await screen.findByText('Waiting for the hub');
  await chooseFor('Note to forget', 'Discard');
  await waitFor(() => expect(screen.queryByText('Note to forget')).not.toBeOnTheScreen());
  expect(savedWaiting()).toEqual([]);
  type('Written after it');
  fireEvent.press(button('Send'));
  fireEvent.press(button('Undo'));
  expect(savedWaiting().map(({ body }) => body)).toEqual(['Note to forget', 'Written after it']);
  expect(useWaitingStore.getState().notes).toEqual(savedWaiting());
});

test('a note that is not sent yet is in the field again after a restart', async () => {
  await open();
  type('Half a thought');
  screen.unmount();
  useDraftStore.setState({ texts: savedDrafts() });
  await open();
  expect(composer()).toHaveProp('value', 'Half a thought');
});

test.each([
  [{ metaKey: true }, 1],
  [{ ctrlKey: true }, 1],
  [{}, 0],
])('Enter with %j sends %i notes', async (modifiers, count) => {
  await open();
  type('Note from a keyboard');
  const preventDefault = jest.fn();
  fireEvent(composer(), 'keyPress', {
    nativeEvent: { key: 'Enter', ...modifiers },
    preventDefault,
  });
  await act(() => Promise.resolve());
  expect(preventDefault).toHaveBeenCalledTimes(count);
  await waitFor(() => expect(sent()).toHaveLength(count));
});

test('a tap copies the whole note, also when it is shown in part', async () => {
  const body = `Note ${'long '.repeat(400)}end`;
  stored = [written('1', { body })];
  renderWithHub(hub, <NotesScreen />);
  const text = await screen.findByText(body);
  expect(text).toHaveProp('numberOfLines', 14);
  fireEvent.press(button('Show more'));
  expect(screen.getByText(body)).not.toHaveProp('numberOfLines', 14);
  expect(button('Show less')).toBeExpanded();
  fireEvent.press(bubble('Note long .*end'));
  expect(await screen.findByText('Message copied')).toBeOnTheScreen();
  expect(setStringAsync).toHaveBeenCalledWith(body);
});

test('a link opens with a tap and from the menu', async () => {
  const open = jest.spyOn(Linking, 'openURL').mockResolvedValue();
  stored = [written('1', { body: 'Look: https://example.com/a.' })];
  await openOnly('Look: https://example.com/a.');
  fireEvent.press(screen.getByRole('link', { name: 'https://example.com/a' }));
  expect(open).toHaveBeenLastCalledWith('https://example.com/a');
  expect(setStringAsync).not.toHaveBeenCalled();
  await chooseFor('Look.*', 'Open the link');
  await waitFor(() => expect(open).toHaveBeenCalledTimes(2));
});

test('a part of a note can be selected in its own window', async () => {
  await openOnlyFirst();
  await chooseFor('Note 1', 'Select a part');
  expect(await screen.findByText('Press and hold the text to begin')).toBeOnTheScreen();
  fireEvent.press(button('Close'));
  await sheetToClose('Select a part');
});

test('deletes a note, also when it is already gone', async () => {
  await openOnlyFirst();
  hub.respond('delete', '/notes/{noteId}', () => {
    stored = [];
    return new Response('{"detail":"not found"}', { status: 404 });
  });
  await deleteFirst();
  await untilRemoved();
  expect(await screen.findByText('No messages yet')).toBeOnTheScreen();
  expect(screen.queryByText('Message not deleted')).toBeNull();
});

test('a deleted note can be brought back', async () => {
  await openOnlyFirst();
  await deleteFirst();
  expect(screen.queryByText('Note 1')).toBeNull();
  await undoRemoval();
  expect(screen.getByText('Note 1')).toBeOnTheScreen();
  expect(hub.countOf('delete', '/notes/{noteId}')).toBe(0);
});

test('says why a note was not deleted', async () => {
  await openOnlyFirst();
  hub.fail('delete', '/notes/{noteId}', 500, { detail: 'the database is away' });
  await deleteFirst();
  expect(await screen.findByText('the database is away')).toBeOnTheScreen();
  expect(screen.getByText('Note 1')).toBeOnTheScreen();
});

async function openOnlyFirst() {
  stored = [written('1')];
  await openOnly('Note 1');
}

async function deleteFirst() {
  await chooseFor('Note 1', 'Delete');
  await screen.findByText('Message deleted');
}

async function openOnly(text: string) {
  renderWithHub(hub, <NotesScreen />);
  await screen.findByText(text);
}

test.each(['light', 'dark'] as const)('every text is readable on the %s theme', async (theme) => {
  act(() => useThemeStore.setState({ theme }));
  stored = [written('2'), written('1', { deviceId: 'desk', deviceName: 'desk.example.test' })];
  await openOnly('Note 2');
  await waitFor(() => expect(bubbles(/^You: Note 2/)).toHaveLength(1));
  type('Note 3');
  await waitFor(() => expect(button('Send')).toBeEnabled());
  const texts = paintedText(tamaguiConfig.themes[theme].background.val);
  expect(texts.map(({ text }) => text)).toEqual(
    expect.arrayContaining(['desk', 'Note 1', 'Note 2', 'Send']),
  );
  expect(texts.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
});
