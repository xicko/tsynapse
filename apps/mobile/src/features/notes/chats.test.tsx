import type { DeviceChat, Note } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { hubNeedsUpdate } from '@/hub/needs-update';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { openApp } from '@/testing/open-app';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { useWaitingStore } from './waiting/waiting-store';

const hub = installFakeHub();
let room: Note[] = [];
let direct: Note[] = [];
let chats: DeviceChat[] = [];

const written = (id: number, deviceId: string, part: Partial<Note> = {}): Note => ({
  id: String(id),
  body: `Words ${id}`,
  deviceId,
  deviceName: `${deviceId}.example.test`,
  createdAt: new Date(Date.UTC(2026, 0, 2, 3, id)).toISOString(),
  ...part,
});

const fromDesk = (id: number, part: Partial<Note> = {}) =>
  written(id, 'desk', { recipientId: 'phone', ...part });

const tab = (name: RegExp | string) => screen.findByRole('tab', { name });
const composer = () => screen.getByLabelText('Message');
const bodies = (method: string, path: string) =>
  hub.requests
    .filter((request) => request.method === method && request.path === path)
    .map(({ body }) => body);

function notesOf({ query }: FakeRequest) {
  const items = query['with'] === 'desk' ? direct : room;
  return { items: query['limit'] === '1' ? items.slice(0, 1) : items };
}

function store({ body }: FakeRequest) {
  const { recipientId, body: text } = body as Pick<Note, 'recipientId' | 'body'>;
  const note = written(50, 'phone', { body: text, ...(recipientId ? { recipientId } : {}) });
  if (recipientId) direct = [note, ...direct];
  else room = [note, ...room];
  return note;
}

beforeEach(() => {
  room = [written(1, 'phone')];
  direct = [];
  chats = [{ deviceId: 'desk', deviceName: 'desk.example.test', takesMessages: true }];
  const desk = createDevice({ id: 'desk', displayName: 'Dr. Desk', os: 'linux' });
  hub.answer('get', '/devices', { items: [createDevice({ id: 'phone', current: true }), desk] });
  hub.answer('get', '/devices/{deviceId}', desk);
  hub.answer('get', '/chats', () => ({ items: chats }));
  hub.answer('get', '/notes', notesOf);
  hub.answer('post', '/notes', store);
  hub.respond('put', '/chats/{deviceId}/received', () => new Response(null, { status: 204 }));
});

afterEach(() => restoreWindow());

test('a message goes to the chosen device alone, and says that it waits for it', async () => {
  await openApp(hub, '/message');
  fireEvent.press(await tab('Dr. Desk'));
  await screen.findByText(/^Only Dr\. Desk gets what you write here\./);
  fireEvent.changeText(composer(), 'Only for you');
  fireEvent.press(screen.getByRole('button', { name: 'Send' }));
  expect(await screen.findByText(/^Waiting for Dr\. Desk/)).toBeOnTheScreen();
  expect(bodies('POST', '/notes')).toEqual([{ body: 'Only for you', recipientId: 'desk' }]);

  direct = direct.map((note) => ({ ...note, deliveredAt: note.createdAt }));
  hub.publish({
    type: 'note.delivered',
    data: { noteId: '50', deviceId: 'phone', recipientId: 'desk' },
  });
  await waitFor(() => expect(screen.queryByText(/^Waiting for/)).not.toBeOnTheScreen());
});

test('a message that got lost still waits when a newer one has arrived', async () => {
  const toDesk = { recipientId: 'desk' };
  direct = [
    written(9, 'phone', { ...toDesk, deliveredAt: '2026-01-02T03:09:30Z' }),
    written(8, 'phone', toDesk),
  ];
  await openApp(hub, '/message?show=desk');
  await screen.findByText('Words 9');
  expect(screen.getAllByText(/^Waiting for Dr\. Desk/)).toHaveLength(1);
});

test('each chat keeps its own draft', async () => {
  await openApp(hub, '/message');
  await screen.findByText('Words 1');
  fireEvent.changeText(composer(), 'For all');
  fireEvent.press(await tab('Dr. Desk'));
  await screen.findByText('No messages yet');
  expect(composer()).toHaveDisplayValue('');
  fireEvent.changeText(composer(), 'For one');
  fireEvent.press(await tab('Everyone'));
  await screen.findByText('Words 1');
  expect(composer()).toHaveDisplayValue('For all');
});

test('a chat is marked until it is opened, and the other device hears once that its message is here', async () => {
  direct = [fromDesk(7)];
  chats = chats.map((chat) => ({ ...chat, latest: fromDesk(7) }));
  await openApp(hub, '/message');
  fireEvent.press(await tab('Dr. Desk, new message'));
  await screen.findByText('Words 7');
  await waitFor(() => expect(bodies('PUT', '/chats/desk/received')).toEqual([{ noteIds: ['7'] }]));
  fireEvent.press(await tab('Everyone'));
  expect(await tab('Dr. Desk')).toBeOnTheScreen();
  expect(screen.queryByRole('tab', { name: /new message/ })).toBeNull();
});

test('the address of a chat opens it, and an unknown one says why nothing can be written', async () => {
  direct = [fromDesk(7, { deliveredAt: '2026-01-02T03:07:00Z' })];
  const app = await openApp(hub, '/message/desk');
  expect(await screen.findByText('Words 7')).toBeOnTheScreen();
  expect(app.getPathnameWithParams()).toMatch(/^\/message\?.*show=desk$/);
  expect(bodies('PUT', '/chats/desk/received')).toEqual([]);

  chats = [{ deviceId: 'desk', deviceName: 'desk.example.test', takesMessages: false }];
  hub.publish({
    type: 'note.created',
    data: { noteId: '9', deviceId: 'desk', recipientId: 'phone' },
  });
  expect(await screen.findByText(/^Dr\. Desk cannot show messages yet/)).toBeOnTheScreen();
  expect(screen.queryByLabelText('Message')).toBeNull();
});

test('a hub that does not know chats shows the room alone', async () => {
  hub.fail('get', '/chats', 404);
  await openApp(hub, '/message');
  await screen.findByText('Words 1');
  expect(screen.queryByRole('tab', { name: 'Everyone' })).toBeNull();
  expect(screen.queryByText(/Could not load/)).toBeNull();
});

test.each([
  ['stays when there are chats', 1],
  ['goes away when there are none', 0],
])('the line of chats keeps its place until they are here, and %s', async (_, count) => {
  chats = chats.slice(0, count);
  const gate = createGate();
  hub.answer('get', '/chats', async () => {
    await gate.pass();
    return { items: chats };
  });
  await openApp(hub, '/message');
  await screen.findByText('Words 1');
  expect(await tab('Everyone')).toBeOnTheScreen();
  gate.open();
  if (count > 0) expect(await tab('Dr. Desk')).toBeOnTheScreen();
  else await waitFor(() => expect(screen.queryByRole('tab')).not.toBeOnTheScreen());
});

test.each([700, 1_400])(
  'the address of a chat never leads to everyone on such a hub, %i wide',
  async (width) => {
    resizeWindow(width);
    hub.fail('get', '/chats', 404);
    await openApp(hub, '/message?show=desk');
    expect(await screen.findByText(hubNeedsUpdate.title)).toBeOnTheScreen();
    expect(screen.queryByLabelText('Message')).toBeNull();
    expect(screen.queryByText('Words 1')).toBeNull();

    fireEvent.press(
      await screen.findByRole(width < 1_000 ? 'tab' : 'button', { name: /^Everyone/ }),
    );
    expect(await screen.findByLabelText('Message')).toBeOnTheScreen();
  },
);

test('the address of a chat with this device itself lets one choose', async () => {
  await openApp(hub, '/message?show=phone');
  expect(await screen.findByText('Choose a chat')).toBeOnTheScreen();
  expect(screen.queryByLabelText('Message')).toBeNull();
  fireEvent.press(await tab('Everyone'));
  expect(await screen.findByLabelText('Message')).toBeOnTheScreen();
});

test('says again that a message is here when the hub did not take it', async () => {
  let isAway = true;
  direct = [fromDesk(7)];
  hub.respond('put', '/chats/{deviceId}/received', () => {
    const status = isAway ? 503 : 204;
    isAway = false;
    return new Response(null, { status });
  });
  await openApp(hub, '/message?show=desk');
  await screen.findByText('Words 7');
  await waitFor(
    () =>
      expect(bodies('PUT', '/chats/desk/received')).toEqual([
        { noteIds: ['7'] },
        { noteIds: ['7'] },
      ]),
    { timeout: 3_000 },
  );
});

test('says of more than a hundred messages that they are here, one hundred at a time', async () => {
  direct = Array.from({ length: 130 }, (_, index) => fromDesk(200 - index));
  await openApp(hub, '/message?show=desk');
  await screen.findByText('Words 200');
  await waitFor(() => expect(bodies('PUT', '/chats/desk/received')).toHaveLength(2));
  const told = bodies('PUT', '/chats/desk/received') as { noteIds: string[] }[];
  expect(told.map(({ noteIds }) => noteIds.length)).toEqual([100, 30]);
  expect(new Set(told.flatMap(({ noteIds }) => noteIds)).size).toBe(130);
});

test('what waits for one device stays in its chat', async () => {
  hub.fail('post', '/notes', 409, { detail: 'this device cannot show messages' });
  await openApp(hub, '/message?show=desk');
  await screen.findByText('No messages yet');
  act(() => useWaitingStore.getState().add(hub.url, 'Never for all', 'desk'));
  expect(await screen.findByText(/^Not sent\./)).toBeOnTheScreen();
  fireEvent.press(await tab('Everyone'));
  await screen.findByText('Words 1');
  expect(screen.queryByText('Never for all')).toBeNull();
});

test('a wide window lists the chats with their last message beside the open one', async () => {
  resizeWindow(1_400);
  chats = chats.map((chat) => ({ ...chat, latest: fromDesk(7) }));
  direct = [fromDesk(7)];
  await openApp(hub, '/message');
  await screen.findAllByText('Words 1');
  fireEvent.press(await screen.findByRole('button', { name: 'Dr. Desk. new message. Words 7' }));
  await waitFor(() => expect(screen.getAllByText('Words 7')).toHaveLength(2));
  expect(screen.getByRole('button', { name: 'Everyone. You: Words 1' })).toBeOnTheScreen();
});

test('the page of a device leads to its chat', async () => {
  const app = await openApp(hub, '/devices/desk');
  fireEvent.press(await screen.findByRole('button', { name: 'Chat' }));
  await waitFor(() => expect(app.getPathnameWithParams()).toMatch(/^\/message\?.*show=desk$/));
});
