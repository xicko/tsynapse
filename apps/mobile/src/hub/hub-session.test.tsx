import { act, screen, waitFor } from '@testing-library/react-native';

import { ConnectionIndicator } from '@/events/connection-indicator';
import { ConnectionToasts } from '@/events/connection-toasts';
import { NodesScreen } from '@/features/nodes/nodes-screen';
import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub } from '@/testing/fake-hub';
import { changeNetwork, networkListeners } from '@/testing/fake-network';
import { FakeSocket, lastSocket } from '@/testing/fake-socket';
import { renderWithHub } from '@/testing/render-with-hub';

const hub = installFakeHub();
const appState = installFakeAppState();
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
  hub.connect();
  return view;
}

test('the first connection does not fetch again', async () => {
  await open();
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  expect(nodeFetches()).toBe(1);
  expect(screen.getByText('Connected to the hub')).toBeOnTheScreen();
  expect(screen.getByLabelText('Connected to the hub')).toBeOnTheScreen();
});

test('after a restart of the hub everything on screen is fetched again', async () => {
  await open();
  hub.disconnect();
  expect(await screen.findByText('Disconnected from the hub')).toBeOnTheScreen();
  expect(screen.getByLabelText('Not connected to the hub')).toBeOnTheScreen();
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  expect(nodeFetches()).toBe(1);
  hub.connect();
  await waitFor(() => expect(nodeFetches()).toBe(2));
  expect(await screen.findByText('Connected to the hub')).toBeOnTheScreen();
});

test('the socket rests in the background and catches up in front', async () => {
  await open();
  appState.change('background');
  expect(lastSocket().closed).toBe(true);
  await act(() => jest.advanceTimersByTimeAsync(120_000));
  expect(FakeSocket.opened).toHaveLength(1);
  appState.change('active');
  expect(FakeSocket.opened).toHaveLength(2);
  hub.connect();
  await waitFor(() => expect(nodeFetches()).toBeGreaterThan(1));
  expect(screen.queryByText('Disconnected from the hub')).toBeNull();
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
