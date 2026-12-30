import type { Settings } from '@tsynapse/api';
import { onlineManager } from '@tanstack/react-query';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { ConnectionWatch } from '@/events/connection-watch';
import { NotesScreen } from '@/features/notes/notes-screen';
import { MessageSettings } from '@/features/settings/messages/message-settings';
import { ConnectionTitle } from '@/navigation/connection-title';
import { storage } from '@/storage/storage';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { removeNow } from './removals';

jest.mock('expo-router', () => ({
  ...jest.requireActual<object>('expo-router'),
  useIsFocused: () => true,
  useFocusEffect: () => undefined,
}));

const hub = installFakeHub();
const written = '2026-01-02T03:04:05Z';
let saved: Settings;

const alerts = () => screen.getByRole('switch', { name: 'Devices go online and offline' });
const quiet = () => screen.getByRole('switch', { name: 'Quiet at a computer' });
const changes = () =>
  hub.requests.filter(({ method }) => method === 'PATCH' || method === 'DELETE');
const kept = () => storage.getAllKeys().filter((key) => key.startsWith('waiting-change/'));
const setOnline = (online: boolean) => act(() => onlineManager.setOnline(online));

beforeEach(() => {
  saved = { alertsEnabled: true, wakeEnabled: true, quietWhileInUse: true, updatedAt: written };
  hub.answer('get', '/settings', () => saved);
  hub.answer('patch', '/settings', ({ body }) => (saved = { ...saved, ...(body as object) }));
});

async function openSettings() {
  const app = renderWithHub(hub, <MessageSettings />);
  await waitFor(() => expect(alerts()).toBeEnabled());
  return app;
}

test('a change without a network shows at once, says that it waits and goes out later', async () => {
  await openSettings();
  setOnline(false);
  fireEvent.press(alerts());
  expect(await screen.findByText('Waits for the hub')).toBeOnTheScreen();
  expect(alerts()).not.toBeChecked();
  expect(alerts()).not.toBeBusy();
  expect(quiet()).toBeChecked();
  expect(changes()).toHaveLength(0);
  expect(kept()).toHaveLength(1);
  setOnline(true);
  await waitFor(() => expect(saved.alertsEnabled).toBe(false));
  await waitFor(() => expect(screen.queryByText('Waits for the hub')).not.toBeOnTheScreen());
  expect(alerts()).not.toBeChecked();
  expect(kept()).toHaveLength(0);
});

test('changes survive the end of the app and go out in their order', async () => {
  const before = await openSettings();
  setOnline(false);
  fireEvent.press(alerts());
  fireEvent.press(quiet());
  await waitFor(() => expect(alerts()).not.toBeChecked());
  fireEvent.press(alerts());
  await waitFor(() => expect(kept()).toHaveLength(3));
  before.unmount();
  expect(kept()).toHaveLength(3);
  renderWithHub(hub, <MessageSettings />);
  expect(kept()).toHaveLength(3);
  setOnline(true);
  await waitFor(() => expect(kept()).toHaveLength(0));
  expect(changes().map(({ body }) => body)).toEqual([
    { alertsEnabled: false },
    { quietWhileInUse: false },
    { alertsEnabled: true },
  ]);
  await waitFor(() => expect(quiet()).not.toBeChecked());
  expect(alerts()).toBeChecked();
});

test('a change that waited for a week does not go out any more, and nothing of it stays', async () => {
  const before = await openSettings();
  setOnline(false);
  fireEvent.press(alerts());
  await waitFor(() => expect(kept()).toHaveLength(1));
  before.unmount();
  const [key = ''] = kept();
  const change = JSON.parse(storage.getString(key) ?? '') as { submittedAt: number };
  const aWeek = 7 * 24 * 60 * 60 * 1_000;
  storage.set(key, JSON.stringify({ ...change, submittedAt: change.submittedAt - aWeek }));
  renderWithHub(hub, <MessageSettings />);
  expect(kept()).toHaveLength(0);
  setOnline(true);
  await waitFor(() => expect(alerts()).toBeEnabled());
  expect(alerts()).toBeChecked();
  expect(changes()).toHaveLength(0);
});

test('a change waits while the hub does not answer, and is not reported as an error', async () => {
  await openSettings();
  hub.reachable = false;
  fireEvent.press(alerts());
  expect(await screen.findByText('Waits for the hub')).toBeOnTheScreen();
  expect(screen.queryByRole('alert')).toBeNull();
  hub.reachable = true;
  await waitFor(() => expect(saved.alertsEnabled).toBe(false));
});

test('a change that the hub refuses after all is undone, and the next one goes on', async () => {
  await openSettings();
  setOnline(false);
  fireEvent.press(alerts());
  fireEvent.press(quiet());
  hub.fail('patch', '/settings', 422, { detail: 'not like this' });
  await waitFor(() => expect(kept()).toHaveLength(2));
  setOnline(true);
  expect((await screen.findAllByText('not like this')).length).toBeGreaterThan(0);
  await waitFor(() => expect(kept()).toHaveLength(0));
  expect(changes()).toHaveLength(2);
  await waitFor(() => expect(alerts()).toBeChecked());
  expect(quiet()).toBeChecked();
});

test('changes for another hub stay where they are', async () => {
  const change = {
    hubUrl: 'http://other.test:7420',
    mutationKey: ['settings', 'change'],
    variables: { alertsEnabled: false },
    submittedAt: Date.now(),
  };
  storage.set('waiting-change/other', JSON.stringify(change));
  storage.set('waiting-change/old', JSON.stringify({ ...change, hubUrl: hub.url, submittedAt: 1 }));
  storage.set('waiting-change/broken', '{');
  await openSettings();
  expect(kept()).toEqual(['waiting-change/other']);
  expect(alerts()).toBeChecked();
  expect(changes()).toHaveLength(0);
});

test('the line under the title counts what waits, and a deleted note is gone at once', async () => {
  const note = { id: 'n1', body: 'bread', deviceId: 'd1', deviceName: 'phone', createdAt: written };
  hub.answer('get', '/notes', { items: [note] });
  hub.answer('get', '/devices', { items: [] });
  hub.respond('delete', '/notes/{noteId}', () => new Response(null, { status: 204 }));
  renderWithHub(
    hub,
    <ConnectionWatch>
      <ConnectionTitle>Chat</ConnectionTitle>
      <NotesScreen />
    </ConnectionWatch>,
  );
  expect(await screen.findByText('bread')).toBeOnTheScreen();
  setOnline(false);
  fireEvent(screen.getByRole('button', { name: /bread/ }), 'longPress');
  fireEvent.press(await screen.findByRole('button', { name: 'Delete' }));
  await screen.findByText('Message deleted');
  expect(screen.queryByText('bread')).toBeNull();
  act(() => removeNow());
  expect(await screen.findByRole('button', { name: /1 change waits/ })).toBeOnTheScreen();
  setOnline(true);
  await waitFor(() => expect(changes()).toHaveLength(1));
});
