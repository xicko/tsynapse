import type { Settings } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { MessageSettings } from './message-settings';
import { MessagesScreen } from './messages-screen';

const hub = installFakeHub();
const settings: Settings = {
  alertsEnabled: true,
  wakeEnabled: true,
  quietWhileInUse: true,
  updatedAt: '2026-01-02T03:04:05Z',
};
let saved = settings;

const alerts = () => screen.getByRole('switch', { name: 'Devices go online and offline' });
const quiet = () => screen.getByRole('switch', { name: 'Quiet at a computer' });

function store({ body }: FakeRequest) {
  saved = { ...saved, ...(body as object) };
  return saved;
}

afterEach(() => jest.useRealTimers());

beforeEach(() => {
  saved = settings;
  hub.answer('get', '/settings', () => saved);
  hub.answer('patch', '/settings', store);
});

async function open() {
  renderWithHub(hub, <MessagesScreen />);
  await waitFor(() => expect(alerts()).toBeChecked());
}

test('switches cannot be used before the settings are known', async () => {
  hub.answer('get', '/settings', () => new Promise<never>(() => undefined));
  renderWithHub(hub, <MessagesScreen />);
  expect(alerts()).toBeDisabled();
  expect(alerts()).toBeBusy();
  expect(screen.getByRole('button', { name: /^In the morning.*Loading…$/ })).toBeDisabled();
  expect(screen.queryByText('No data')).not.toBeOnTheScreen();
  await act(() => Promise.resolve());
});

test.each([
  { status: 500, detail: 'the database is away', said: 'The database is away.', retries: 1 },
  { status: 403, detail: 'not for this account', said: 'Not for this account.', retries: 0 },
])('settings that failed with $status say why', async ({ status, detail, said, retries }) => {
  hub.fail('get', '/settings', status, { detail });
  renderWithHub(hub, <MessageSettings />);
  expect(await screen.findByText(said)).toBeOnTheScreen();
  expect(screen.getAllByText('No data')).toHaveLength(4);
  expect(alerts()).not.toBeBusy();
  expect(screen.queryAllByRole('button', { name: 'Retry' })).toHaveLength(retries);
});

test('a change shows at once and sends only that field', async () => {
  const saving = createGate();
  hub.answer('patch', '/settings', async (request) => {
    await saving.pass();
    return store(request);
  });
  await open();
  fireEvent.press(alerts());
  await waitFor(() => expect(saving.wasReached()).toBe(true));
  expect(alerts()).not.toBeChecked();
  expect(alerts()).toBeBusy();
  expect(quiet()).not.toBeBusy();
  saving.open();
  await waitFor(() => expect(hub.countOf('get', '/settings')).toBe(2));
  expect(alerts()).not.toBeChecked();
  expect(alerts()).not.toBeBusy();
  expect(hub.requests.find(({ method }) => method === 'PATCH')?.body).toEqual({
    alertsEnabled: false,
  });
});

test('a refused change goes back and says why, without undoing the other switch', async () => {
  await open();
  hub.respond('patch', '/settings', ({ body }) => {
    if (typeof body === 'object' && body && 'alertsEnabled' in body) {
      return new Response('{"detail":"alerts are locked"}', {
        status: 409,
        headers: { 'content-type': 'application/problem+json' },
      });
    }
    return Response.json(store({ method: 'PATCH', path: '/settings', query: {}, body }));
  });
  fireEvent.press(alerts());
  fireEvent.press(quiet());
  expect(await screen.findByText('alerts are locked')).toBeOnTheScreen();
  await waitFor(() => expect(alerts()).toBeChecked());
  await waitFor(() => expect(saved.quietWhileInUse).toBe(false));
  await waitFor(() => expect(quiet()).not.toBeChecked());
});

test('a hub that stops answering gets the changes in their order when it is back', async () => {
  jest.useFakeTimers();
  await open();
  const silent = () => new Promise<never>(() => undefined);
  hub.answer('patch', '/settings', silent);
  fireEvent.press(alerts());
  fireEvent.press(quiet());
  await act(() => jest.advanceTimersByTimeAsync(19_000));
  expect(alerts()).toBeBusy();
  expect(quiet()).toBeBusy();
  expect(hub.countOf('patch', '/settings')).toBe(1);

  hub.answer('patch', '/settings', store);
  await act(() => jest.advanceTimersByTimeAsync(2_000));
  expect(screen.getAllByText('Waits for the hub')).toHaveLength(2);
  expect(screen.queryByText('Not saved')).toBeNull();
  await act(() => jest.advanceTimersByTimeAsync(2_000));
  expect(screen.queryByText('Waits for the hub')).toBeNull();
  expect(alerts()).not.toBeChecked();
  expect(alerts()).not.toBeBusy();
  expect(quiet()).not.toBeChecked();
  expect(quiet()).not.toBeBusy();
  expect(saved).toMatchObject({ alertsEnabled: false, quietWhileInUse: false });
});

test('phones ring again at a computer, and an older hub has no such switch', async () => {
  const mayBeQuiet = () => screen.queryByRole('switch', { name: 'Quiet at a computer' });
  await open();
  await hub.connect();
  expect(quiet()).toBeChecked();
  fireEvent.press(quiet());
  await waitFor(() => expect(saved.quietWhileInUse).toBe(false));
  await waitFor(() => expect(quiet()).not.toBeChecked());
  saved = { alertsEnabled: true, wakeEnabled: true, updatedAt: settings.updatedAt };
  hub.publish({ type: 'settings.updated', data: undefined });
  await waitFor(() => expect(mayBeQuiet()).not.toBeOnTheScreen());
});

const oneRings = () => screen.queryByRole('switch', { name: 'Ring where I am' });

test('one phone rings alone only after a choice', async () => {
  saved = { ...settings, ringsOnPhoneInUse: false };
  await open();
  expect(oneRings()).not.toBeChecked();
  fireEvent.press(screen.getByRole('switch', { name: 'Ring where I am' }));
  await waitFor(() => expect(saved.ringsOnPhoneInUse).toBe(true));
  await waitFor(() => expect(oneRings()).toBeChecked());
});

test('an older hub cannot let one phone ring alone', async () => {
  await open();
  expect(oneRings()).toBeNull();
});

test('a change made on another device arrives through its event', async () => {
  await open();
  await hub.connect();
  saved = { ...saved, quietWhileInUse: false };
  hub.publish({ type: 'settings.updated', data: undefined });
  await waitFor(() => expect(quiet()).not.toBeChecked());
});

test('messages about a kind of problem can be turned off', async () => {
  const kinds = [{ kind: 'disk', label: 'The disk of the hub is full', muted: false }];
  hub.answer('get', '/problems', { items: [], kinds });
  hub.answer('patch', '/problem-kinds/{kind}', { kind: 'disk', label: '', muted: true });
  await open();
  const full = await screen.findByRole('switch', { name: 'The disk of the hub is full' });
  expect(full).toBeChecked();
  fireEvent.press(full);
  await waitFor(() => expect(hub.countOf('patch', '/problem-kinds/disk')).toBe(1));
  expect(hub.requests.find(({ method }) => method === 'PATCH')?.body).toEqual({ muted: true });
});
