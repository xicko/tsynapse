import { act, screen, waitFor } from '@testing-library/react-native';
import { Platform } from 'react-native';

import { ConnectionWatch } from '@/events/connection-watch';
import { NodesScreen } from '@/features/nodes/nodes-screen';
import { ConnectionTitle } from '@/navigation/connection-title';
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
const line = () => screen.queryByRole('button', { name: /Show what to do$/ });
const wait = (time: number) => act(() => jest.advanceTimersByTimeAsync(time));
const nodeFetches = () => hub.countOf('get', '/nodes');

beforeEach(() => {
  jest.useFakeTimers();
  hub.answer('get', '/nodes', { items: [] });
});
afterEach(() => jest.useRealTimers());

async function open() {
  const view = renderWithHub(
    hub,
    <ConnectionWatch>
      <ConnectionTitle>Computers</ConnectionTitle>
      <NodesScreen />
    </ConnectionWatch>,
  );
  await screen.findByText('No computers yet');
  await hub.connect();
  return view;
}

test('a working connection is not talked about', async () => {
  await open();
  await wait(10_000);
  expect(line()).toBeNull();
});

test('a hub that never answers is reported after a few seconds', async () => {
  renderWithHub(
    hub,
    <ConnectionWatch>
      <ConnectionTitle>Computers</ConnectionTitle>
    </ConnectionWatch>,
  );
  await wait(3_900);
  expect(line()).toBeNull();
  await wait(200);
  expect(line()).toBeOnTheScreen();
});

test('a short gap stays quiet', async () => {
  await open();
  hub.disconnect();
  await wait(2_000);
  await hub.connect();
  await wait(10_000);
  expect(line()).toBeNull();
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
  expect(line()).toBeNull();
  await hub.connect();
  expect(await screen.findByText('desk')).toBeOnTheScreen();
  expect(line()).toBeNull();
});

test('a device without a network is not shown as connected', async () => {
  await open();
  changeNetwork('NONE');
  expect(lastSocket().closed).toBe(true);
  await wait(5_000);
  expect(line()).toHaveAccessibleName(/^Offline/);
  changeNetwork('WIFI');
  await hub.connect();
  expect(line()).toBeNull();
  expect(screen.queryByText(/^Offline/)).toBeNull();
});

test('a hub on this device needs no network', async () => {
  renderInApp(
    <HubSessionProvider hubUrl="http://127.0.0.1:7420">
      <ConnectionWatch>
        <ConnectionTitle>Computers</ConnectionTitle>
        <NodesScreen />
      </ConnectionWatch>
    </HubSessionProvider>,
  );
  await screen.findByText('No computers yet');
  await hub.connect();
  changeNetwork('NONE');
  await wait(5_000);
  expect(line()).toBeNull();
  expect(screen.queryByText(/offline/)).toBeNull();
});

test('after a restart of the hub everything on screen is fetched again', async () => {
  await open();
  hub.disconnect();
  const before = nodeFetches();
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  expect(nodeFetches()).toBe(before);
  await hub.connect();
  await waitFor(() => expect(nodeFetches()).toBe(before + 1));
});

test('a longer loss is shown until the hub is back', async () => {
  await open();
  hub.disconnect();
  await wait(5_000);
  expect(line()).toHaveAccessibleName(/^No connection/);
  await hub.connect();
  expect(line()).toBeNull();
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
  expect(line()).toBeNull();
});

test('coming back reads each list once', async () => {
  await open();
  appState.change('background');
  await wait(120_000);
  const before = nodeFetches();
  appState.change('active');
  await hub.connect();
  await wait(10_000);
  expect(nodeFetches()).toBe(before + 1);
});

test('coming back reads the lists also when only the socket fails', async () => {
  await open();
  appState.change('background');
  await wait(120_000);
  const before = nodeFetches();
  appState.change('active');
  await wait(2_900);
  expect(nodeFetches()).toBe(before);
  await wait(200);
  expect(nodeFetches()).toBe(before + 1);
});

test('a page that is left open keeps its socket and reads nothing again', async () => {
  await open();
  const before = nodeFetches();
  for (let beat = 0; beat < 20; beat += 1) {
    await wait(30_000);
    hub.publish({ type: 'heartbeat', data: undefined });
  }
  expect(FakeSocket.opened).toHaveLength(1);
  expect(nodeFetches()).toBe(before);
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
