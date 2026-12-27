import type { Device, Node } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';

import { createDevice } from '@/testing/device-fixture';
import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub, json, problem } from '@/testing/fake-hub';

import { useTerminalStore } from './terminal-store';
import {
  answerTerminals,
  createTerminal,
  desk,
  laptop,
  openTerminalTab,
  streamOf,
} from './testing/open-terminals';

jest.mock('./emulator/emulator-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakeEmulatorView: unknown }>('./testing/fake-emulator')
    .FakeEmulatorView,
}));
jest.mock('./uses-touch');

const hub = installFakeHub();
const appState = installFakeAppState();
const minute = 60_000;

let sleeping: Device;
let nodes: readonly Node[];

const mini = createDevice({ id: 'mini', os: 'macos' });
const offDesk: Node = { ...desk, connected: false };

const asleep = (overrides: Partial<Device> = {}): Device =>
  createDevice({
    id: desk.id,
    displayName: 'desk',
    os: 'linux',
    online: false,
    wakeHelp: { chance: 'likely', helpers: ['mini'] },
    ...overrides,
    config: { macAddress: '00:00:5e:00:53:01' },
  });

const startedNow = (): Device['lastWake'] => ({
  startedAt: new Date().toISOString(),
  cameOnline: false,
  sure: true,
});

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const wakes = () => hub.countOf('post', '/devices/{deviceId}/wake');
const opened = () => hub.countOf('post', '/terminals');

function change(device: Partial<Device>, connected = false) {
  sleeping = { ...sleeping, ...device };
  nodes = [connected ? desk : offDesk, laptop];
}

function tell() {
  hub.publish({ type: 'device.updated', data: { deviceId: desk.id } });
  hub.publish({ type: 'node.updated', data: { nodeId: desk.id } });
}

async function pass(time: number) {
  await act(() => jest.advanceTimersByTimeAsync(time));
}

async function openTab(live = true) {
  const app = await openTerminalTab(hub);
  await screen.findByRole('button', { name: /^Open a terminal on laptop/ });
  if (live) await hub.connect();
  return app;
}

async function wakeAndOpen() {
  fireEvent.press(await screen.findByRole('button', { name: 'Wake and open. desk' }));
  await waitFor(() => expect(wakes()).toBe(1));
  await screen.findByRole('button', { name: 'Waking desk…. desk' });
}

beforeEach(() => {
  useTerminalStore.setState(useTerminalStore.getInitialState(), true);
  answerTerminals(hub);
  sleeping = asleep();
  nodes = [offDesk, laptop];
  hub.answer('get', '/nodes', () => ({ items: nodes }));
  hub.answer('get', '/devices', () => ({ items: [sleeping, mini] }));
  hub.answer('post', '/terminals', createTerminal('one'));
  hub.respond('post', '/devices/{deviceId}/wake', () => {
    change({ lastWake: startedNow() });
    return json(202, undefined);
  });
});

test('one press wakes the computer and opens the terminal once, when it is there', async () => {
  await openTab();
  expect(screen.getByText('Off. mini will wake it')).toBeOnTheScreen();
  await wakeAndOpen();
  expect(
    screen.getByText(
      'Waiting for desk. It can take up to 3 minutes. Then the terminal opens by itself.',
    ),
  ).toBeOnTheScreen();
  expect(button('Waking desk…. desk')).toBeBusy();
  await pass(42_000);
  expect(screen.getByText('0:42', { includeHiddenElements: true })).toBeOnTheScreen();

  change({ online: true });
  tell();
  expect(await screen.findByText(/^desk is on. Waiting for tsynapse there/)).toBeOnTheScreen();
  expect(opened()).toBe(0);
  change({ online: true }, true);
  tell();
  expect(await screen.findByRole('button', { name: 'Terminal: desk' })).toBeOnTheScreen();
  tell();
  await pass(5_000);
  expect(opened()).toBe(1);
  expect(wakes()).toBe(1);
});

test('without a live connection the app asks again by itself', async () => {
  await openTab(false);
  await wakeAndOpen();
  change({ online: true }, true);
  await pass(6_000);
  await waitFor(() => expect(opened()).toBe(1));
});

test('a computer that does not come says why, and a press tries again', async () => {
  await openTab();
  await wakeAndOpen();
  const lastWake = { ...startedNow(), finishedAt: new Date().toISOString() } as Device['lastWake'];
  change({ lastWake });
  tell();
  expect(await screen.findByText(/^desk did not come online within 3 minutes/)).toBeOnTheScreen();
  fireEvent.press(button('Wake and open. desk'));
  await waitFor(() => expect(wakes()).toBe(2));
  expect(opened()).toBe(0);
});

test('leaving the page ends it: the computer wakes, but nothing opens', async () => {
  await openTab();
  await wakeAndOpen();
  act(() => router.navigate('/devices'));
  await pass(1_000);
  change({ online: true }, true);
  tell();
  await pass(5_000);
  act(() => router.navigate('/terminal'));
  await pass(5_000);
  expect(await screen.findByRole('button', { name: 'Open a terminal on desk' })).toBeOnTheScreen();
  expect(opened()).toBe(0);
});

test('Cancel ends it, and a wake that still runs can be joined without another one', async () => {
  await openTab();
  await wakeAndOpen();
  fireEvent.press(button('Cancel'));
  fireEvent.press(await screen.findByRole('button', { name: 'Open when it is on. desk' }));
  await screen.findByRole('button', { name: 'Waking desk…. desk' });
  change({ online: true }, true);
  tell();
  await waitFor(() => expect(opened()).toBe(1));
  expect(wakes()).toBe(1);
});

test('after Cancel nothing opens when the computer comes', async () => {
  await openTab();
  await wakeAndOpen();
  fireEvent.press(button('Cancel'));
  change({ online: true }, true);
  tell();
  expect(await screen.findByRole('button', { name: 'Open a terminal on desk' })).toBeOnTheScreen();
  await pass(5_000);
  expect(opened()).toBe(0);
});

test('a short look at another app changes nothing, and nothing opens behind it', async () => {
  await openTab();
  await wakeAndOpen();
  appState.change('background');
  change({ online: true }, true);
  await pass(minute);
  expect(opened()).toBe(0);
  appState.change('active');
  tell();
  await waitFor(() => expect(opened()).toBe(1));
});

test('after a long time in the background the app asks again', async () => {
  await openTab();
  await wakeAndOpen();
  appState.change('background');
  change({ online: true }, true);
  await pass(10 * minute);
  appState.change('active');
  tell();
  await pass(5_000);
  expect(opened()).toBe(0);
  expect(screen.getByText(/^desk is on\. You asked a while ago/)).toBeOnTheScreen();
  fireEvent.press(await screen.findByRole('button', { name: 'Open a terminal on desk' }));
  await waitFor(() => expect(opened()).toBe(1));
});

test('a wake that somebody started a moment before is joined', async () => {
  await openTab();
  hub.respond('post', '/devices/{deviceId}/wake', () => {
    change({ lastWake: startedNow() });
    return problem(429, { detail: 'this device was woken less than a minute ago' });
  });
  await wakeAndOpen();
  await pass(1_000);
  expect(screen.queryByText(/less than a minute ago/)).toBeNull();
  change({ online: true }, true);
  tell();
  await waitFor(() => expect(opened()).toBe(1));
});

test('a wake that the hub refuses ends it with the reason', async () => {
  await openTab();
  const detail = 'no other connected node can send wake-on-LAN packets';
  hub.respond('post', '/devices/{deviceId}/wake', () => problem(503, { detail }));
  fireEvent.press(await screen.findByRole('button', { name: 'Wake and open. desk' }));
  expect(await screen.findByText(detail)).toBeOnTheScreen();
  expect(button('Wake and open. desk')).toBeEnabled();
  expect(opened()).toBe(0);
});

test('nobody on its network: the page names the computer to turn on', async () => {
  const seenAt = new Date(Date.now() - 125 * minute).toISOString();
  const lastBeside = { deviceId: 'mini', seenAt, stillThere: false };
  sleeping = asleep({ wakeHelp: { chance: 'no-node', helpers: [], lastBeside } });
  await openTab();
  expect(
    await screen.findByText(
      /No computer in the network of desk is on. Last seen there: mini, 2 h ago\.$/,
    ),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Wake/ })).toBeNull();
});

test('the computer of the hub is never offered for waking', async () => {
  sleeping = asleep({ hostsHub: true });
  await openTab();
  expect(await screen.findByText('Not connected')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Wake/ })).toBeNull();
});

test('a computer that offers no terminals is not woken for one', async () => {
  nodes = [{ ...offDesk, capabilities: ['wake'] }, laptop];
  await openTab();
  expect(await screen.findByText('Not connected')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Wake/ })).toBeNull();
});

test.each([
  ['is offered', {}, true],
  ['is not offered for the computer of the hub', { hostsHub: true }, false],
])('waking %s where a terminal waits for its computer', async (_, fields, isOffered) => {
  change(fields);
  hub.answer('get', '/terminals', { items: [createTerminal('one')] });
  await openTerminalTab(hub, 'one');
  act(() => streamOf('one').receive('{"node":"away"}'));
  expect(await screen.findByText('desk is offline, the terminal waits for it')).toBeOnTheScreen();
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  if (!isOffered) {
    expect(screen.queryByRole('button', { name: /^Wake/ })).toBeNull();
    return;
  }
  fireEvent.press(button('Wake desk'));
  expect(await screen.findByText(/After sleep this terminal continues\.$/)).toBeOnTheScreen();
  expect(wakes()).toBe(1);
  act(() => streamOf('one').receive('{"node":"linked"}'));
  expect(screen.queryByText(/After sleep/)).toBeNull();
});
