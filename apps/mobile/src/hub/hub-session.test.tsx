import { act, screen, waitFor } from '@testing-library/react-native';
import { Platform } from 'react-native';

import { ConnectionIndicator } from '@/events/connection-indicator';
import { ConnectionToasts } from '@/events/connection-toasts';
import { NodesScreen } from '@/features/nodes/nodes-screen';
import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub } from '@/testing/fake-hub';
import { changeNetwork, networkListeners } from '@/testing/fake-network';
import { FakeSocket, lastSocket } from '@/testing/fake-socket';
import { createGate } from '@/testing/gate';
import { renderInApp } from '@/testing/render-in-app';
import { renderWithHub } from '@/testing/render-with-hub';

import { HubSessionProvider } from './hub-session';

const hub = installFakeHub();
const appState = installFakeAppState();
const desktop = {
  id: 'node-1',
  name: 'desk.example.ts.net',
  displayName: 'desk',
  os: 'linux',
  arch: 'amd64',
  version: '0.1.0',
  capabilities: [],
  withheldCapabilities: [],
  connected: true,
  connectedAt: '2026-01-02T03:04:05Z',
};
const nodeFetches = () => hub.countOf('get', '/nodes');

beforeEach(() => {
  jest.useFakeTimers();
  hub.answer('get', '/nodes', { items: [] });
});
afterEach(() => jest.useRealTimers());

async function open() {
  const view = renderWithHub(
    hub,
    <>
      <ConnectionToasts />
      <ConnectionIndicator />
      <NodesScreen />
    </>,
  );
  await screen.findByText('No computers yet');
  await hub.connect();
  return view;
}

test('the first connection is announced', async () => {
  await open();
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  expect(screen.getByText('Connected to the hub')).toBeOnTheScreen();
  expect(screen.getByLabelText('Connected to the hub')).toBeOnTheScreen();
});

test('a change between the first answer and the first connection is not missed', async () => {
  renderWithHub(hub, <NodesScreen />);
  await screen.findByText('No computers yet');
  hub.answer('get', '/nodes', { items: [desktop] });
  await hub.connect();
  expect(await screen.findByText('desk')).toBeOnTheScreen();
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  expect(nodeFetches()).toBe(2);
});

test('the first connection does not cut off an answer that is on its way', async () => {
  const slow = createGate();
  hub.answer('get', '/nodes', async () => {
    await slow.pass();
    return { items: [desktop] };
  });
  renderWithHub(hub, <NodesScreen />);
  await waitFor(() => expect(slow.wasReached()).toBe(true));
  act(() => lastSocket().receiveEvent('ready'));
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  expect(nodeFetches()).toBe(1);
  slow.open();
  expect(await screen.findByText('desk')).toBeOnTheScreen();
  await waitFor(() => expect(nodeFetches()).toBe(2));
});

test('a socket that died without a word is replaced, and what it missed is fetched', async () => {
  await open();
  const dead = lastSocket();
  hub.answer('get', '/nodes', { items: [desktop] });
  await act(() => jest.advanceTimersByTimeAsync(60_000));
  expect(dead.closed).toBe(true);
  expect(screen.getByLabelText('Connected to the hub')).toBeOnTheScreen();
  await hub.connect();
  expect(await screen.findByText('desk')).toBeOnTheScreen();
  expect(screen.queryByText('Disconnected from the hub')).toBeNull();
});

test('a device without a network is not shown as connected', async () => {
  await open();
  changeNetwork('NONE');
  expect(lastSocket().closed).toBe(true);
  expect(screen.getByLabelText('Not connected to the hub')).toBeOnTheScreen();
  expect(screen.getByText(/This device is offline/)).toBeOnTheScreen();
  changeNetwork('WIFI');
  await hub.connect();
  expect(screen.getByLabelText('Connected to the hub')).toBeOnTheScreen();
  expect(screen.queryByText(/This device is offline/)).toBeNull();
});

test('a hub on this device needs no network', async () => {
  renderInApp(
    <HubSessionProvider hubUrl="http://127.0.0.1:7420">
      <ConnectionIndicator />
      <NodesScreen />
    </HubSessionProvider>,
  );
  await screen.findByText('No computers yet');
  await hub.connect();
  changeNetwork('NONE');
  expect(screen.getByLabelText('Connected to the hub')).toBeOnTheScreen();
  expect(screen.queryByText(/offline/)).toBeNull();
});

test('after a restart of the hub everything on screen is fetched again', async () => {
  await open();
  hub.disconnect();
  expect(await screen.findByText('Disconnected from the hub')).toBeOnTheScreen();
  expect(screen.getByLabelText('Not connected to the hub')).toBeOnTheScreen();
  const before = nodeFetches();
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  expect(nodeFetches()).toBe(before);
  await hub.connect();
  await waitFor(() => expect(nodeFetches()).toBe(before + 1));
  expect(await screen.findByText('Connected to the hub')).toBeOnTheScreen();
});

test('the socket rests in the background and catches up in front', async () => {
  await open();
  const before = nodeFetches();
  appState.change('background');
  expect(lastSocket().closed).toBe(true);
  await act(() => jest.advanceTimersByTimeAsync(120_000));
  expect(FakeSocket.opened).toHaveLength(1);
  appState.change('active');
  expect(FakeSocket.opened).toHaveLength(2);
  await hub.connect();
  await waitFor(() => expect(nodeFetches()).toBeGreaterThan(before));
  expect(screen.queryByText('Disconnected from the hub')).toBeNull();
});

test('coming back to the page replaces a socket that was quiet for long', async () => {
  jest.replaceProperty(Platform, 'OS', 'web');
  await open();
  appState.change('background');
  appState.change('active');
  expect(FakeSocket.opened).toHaveLength(1);
  jest.setSystemTime(Date.now() + 3_600_000);
  appState.change('active');
  expect(FakeSocket.opened).toHaveLength(2);
});

test('looking at another app for a moment keeps the socket', async () => {
  await open();
  appState.change('inactive');
  appState.change('active');
  expect(lastSocket().closed).toBe(false);
  expect(FakeSocket.opened).toHaveLength(1);
});

test('moving to another network opens a new socket at once', async () => {
  await open();
  changeNetwork('CELLULAR');
  expect(FakeSocket.opened).toHaveLength(2);
});

test('nothing runs after the session ends', async () => {
  const view = await open();
  hub.disconnect();
  view.unmount();
  const opened = FakeSocket.opened.length;
  jest.advanceTimersByTime(120_000);
  appState.change('active');
  changeNetwork('CELLULAR');
  expect(FakeSocket.opened).toHaveLength(opened);
  expect(networkListeners()).toBe(0);
});
