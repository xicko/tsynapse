import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { QueryClient } from '@tanstack/react-query';

import { storage } from '@/storage/storage';
import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { openFromMore } from '@/testing/open-from-more';
import {
  answerAsConnected,
  openShellTab,
  phone,
  pressTab,
  selectDevice,
  tablet,
} from '@/testing/open-shell-tab';

const appState = installFakeAppState();
const hub = installFakeHub();
const unlockPath = '/devices/{deviceId}/adb/unlock';
const pin = 'Secret0042';

const field = () => screen.getByLabelText('PIN or password');
const unlock = () => fireEvent.press(screen.getByRole('button', { name: 'Unlock' }));
const sent = () => hub.requests.filter(({ path }) => path.endsWith('/adb/unlock'));
const accept = () => new Response(null, { status: 204 });

let clients: QueryClient[] = [];
let logs: readonly jest.SpiedFunction<typeof console.log>[];

function expectNoTraceOfPin() {
  const client = clients.at(-1);
  if (!client) throw new Error('the app has no query client');
  const queries = client.getQueryCache().getAll();
  const mutations = client.getMutationCache().getAll();
  const remembered = JSON.stringify([
    queries.map(({ queryKey, state }) => [queryKey, state, String(state.error)]),
    mutations.map(({ options, state }) => [options, state, String(state.error)]),
    storage.getAllKeys().map((key) => storage.getString(key)),
    logs.flatMap(({ mock }) => mock.calls.map(String)),
    screen.toJSON(),
  ]);
  expect(remembered).toContain('adb');
  expect(remembered).not.toContain(pin);
}

beforeEach(() => {
  clients = [];
  jest.spyOn(QueryClient.prototype, 'mount').mockImplementation(function (this: QueryClient) {
    clients.push(this);
  });
  logs = (['log', 'info', 'warn', 'error', 'debug'] as const).map((level) =>
    jest.spyOn(console, level).mockImplementation(() => undefined),
  );
  answerAsConnected(hub);
  hub.respond('post', unlockPath, accept);
});

test('the PIN is hidden, sent once and gone from the app at once', async () => {
  const unlocking = createGate();
  hub.respond('post', unlockPath, async () => {
    await unlocking.pass();
    return accept();
  });
  await openShellTab(hub, 'Actions');
  expect(field().props.secureTextEntry).toBe(true);
  fireEvent.changeText(field(), pin);
  unlock();
  expect(field().props.value).toBe('');
  await waitFor(() => expect(unlocking.wasReached()).toBe(true));
  expect(screen.getByRole('button', { name: 'Unlocking…' })).toBeDisabled();
  expectNoTraceOfPin();
  unlocking.open();
  expect(await screen.findByText('phone is unlocked')).toBeOnTheScreen();
  expectNoTraceOfPin();
  expect(sent()).toEqual([
    expect.objectContaining({ path: '/devices/phone/adb/unlock', body: { pin } }),
  ]);
});

test('unlocking refreshes the line about the connection that it made', async () => {
  hub.answer('get', '/adb/connections', { items: [] });
  hub.fail('post', '/devices/{deviceId}/adb/connect', 503, { detail: 'not yet' });
  hub.respond('post', unlockPath, () => {
    answerAsConnected(hub);
    return accept();
  });
  await openShellTab(hub, 'Actions');
  expect(await screen.findByText('not yet')).toBeOnTheScreen();
  fireEvent.changeText(field(), pin);
  unlock();
  expect(await screen.findByText('Connected through desk', {}, { timeout: 500 })).toBeOnTheScreen();
});

test('two fast presses send the PIN once', async () => {
  await openShellTab(hub, 'Actions');
  fireEvent.changeText(field(), pin);
  const button = screen.getByRole('button', { name: 'Unlock' });
  act(() => {
    fireEvent.press(button);
    fireEvent.press(button);
  });
  expect(await screen.findByText('phone is unlocked')).toBeOnTheScreen();
  expect(sent()).toHaveLength(1);
});

test.each(['', '123', '12 34', '1234;', 'x'.repeat(65), '\u0661\u0662\u0663\u0664'])(
  '"%s" is not sent',
  async (typed) => {
    await openShellTab(hub, 'Actions');
    fireEvent.changeText(field(), typed);
    unlock();
    expect(screen.getByText('Use 4 to 64 letters or digits.')).toBeOnTheScreen();
    expect(sent()).toHaveLength(0);
  },
);

test.each([
  [503, 'no node that can run ADB is connected'],
  [409, 'Still locked. The PIN was wrong, or the phone makes you wait after several wrong ones.'],
  [502, 'the phone did not confirm that its lock screen is in front, so unlocking stopped'],
])(
  'a failure with %s says why without the PIN, which has to be typed again',
  async (status, detail) => {
    hub.fail('post', unlockPath, status, { detail });
    await openShellTab(hub, 'Actions');
    fireEvent.changeText(field(), pin);
    unlock();
    expect(await screen.findByText('Not unlocked')).toBeOnTheScreen();
    await waitFor(() => expect(screen.getAllByText(detail).length).toBe(2));
    expect(field().props['aria-invalid']).toBe(true);
    expect(field().props.value).toBe('');
    expectNoTraceOfPin();
    await act(() => jest.advanceTimersByTimeAsync(120_000));
    expect(sent()).toHaveLength(1);
    fireEvent.changeText(field(), '1');
    await waitFor(() => expect(field().props['aria-invalid']).toBe(false));
  },
);

test('without an answer the PIN is not sent again', async () => {
  hub.answer('post', unlockPath, () => new Promise<never>(() => undefined));
  await openShellTab(hub, 'Actions');
  fireEvent.changeText(field(), pin);
  unlock();
  await act(() => jest.advanceTimersByTimeAsync(91_000));
  expect(screen.getByText('Unlock not confirmed')).toBeOnTheScreen();
  expectNoTraceOfPin();
  expect(sent()).toHaveLength(1);
});

test('a typed PIN does not wait behind another screen, tab, device or app', async () => {
  const app = await openShellTab(hub, 'Actions');
  const typeAgain = () => {
    fireEvent.changeText(field(), pin);
    expect(field().props.value).toBe(pin);
  };

  typeAgain();
  fireEvent.press(screen.getByRole('tab', { name: 'Devices' }));
  await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  await openFromMore('Phone control');
  await waitFor(() => expect(app.getPathname()).toBe('/shell'));
  expect(field().props.value).toBe('');

  typeAgain();
  pressTab('Tools');
  pressTab('Actions');
  expect(field().props.value).toBe('');

  typeAgain();
  appState.change('inactive');
  expect(field().props.value).toBe(pin);
  appState.change('background');
  appState.change('active');
  expect(field().props.value).toBe('');

  typeAgain();
  await selectDevice(phone, tablet);
  expect(field().props.value).toBe('');
  expect(sent()).toHaveLength(0);
});
