import { act, screen, waitFor } from '@testing-library/react-native';

import { ConnectionWatch } from '@/events/connection-watch';
import { NodesScreen } from '@/features/nodes/nodes-screen';

import {
  answerTerminals,
  connectTo,
  createTerminal,
  openTerminalTab,
  streamOf,
} from '@/features/terminals/testing/open-terminals';
import { ConnectionTitle } from '@/navigation/connection-title';
import { storage, storageKeys } from '@/storage/storage';
import { installFakeHub } from '@/testing/fake-hub';
import { FakeSocket, lastSocket } from '@/testing/fake-socket';
import { adbNode } from '@/testing/open-shell-tab';
import { renderWithHub } from '@/testing/render-with-hub';

import { useHubStore } from './hub-store';

jest.mock('@/features/terminals/emulator/emulator-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakeEmulatorView: unknown }>(
    '@/features/terminals/testing/fake-emulator',
  ).FakeEmulatorView,
}));

const hub = installFakeHub();
const other = 'http://[fd7a:115c:a1e0::1]:7420';
const greeting = { hubId: 'hub-1', heartbeatSeconds: 5 };
const wait = (time: number) => act(() => jest.advanceTimersByTimeAsync(time));

const isAtOther = ({ url }: FakeSocket) => url.startsWith(other.replace('http', 'ws'));

async function hearFromHub() {
  await act(async () => {
    lastSocket().receiveEvent('ready', greeting);
    await Promise.resolve();
  });
}

function answerAtOther() {
  for (const socket of FakeSocket.opened) {
    if (isAtOther(socket) && !socket.closed && socket.url.includes('/events')) {
      act(() => socket.receiveEvent('ready', greeting));
    }
  }
}

async function liveThrough(seconds: number) {
  for (let second = 0; second < seconds; second += 1) {
    await wait(1_000);
    answerAtOther();
  }
}

beforeEach(() => {
  jest.useFakeTimers();
  storage.clearAll();
  hub.answer('get', '/nodes', { items: [] });
  hub.answer('get', '/me', {
    login: 'me@example.com',
    displayName: 'Me',
    deviceId: 'phone',
    deviceName: 'phone.example.ts.net',
    hubId: 'hub-1',
    hubAddresses: ['http://100.64.0.1:7420', other],
  });
});
afterEach(() => jest.useRealTimers());

test('lists and live changes go on at the other address within 15 seconds', async () => {
  renderWithHub(
    hub,
    <ConnectionWatch>
      <ConnectionTitle>Computers</ConnectionTitle>
      <NodesScreen />
    </ConnectionWatch>,
  );
  await screen.findByText('No computers yet');
  await hearFromHub();
  await waitFor(() => expect(hub.countOf('get', '/me')).toBe(1));
  await wait(100);

  hub.silentAddresses.add(hub.url);
  hub.answer('get', '/nodes', { items: [{ ...adbNode, displayName: 'desk' }] });
  await liveThrough(15);
  expect(isAtOther(lastSocket())).toBe(true);
  expect(screen.getByText('desk')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /Show what to do$/ })).toBeNull();
});

test('an open terminal goes on there, and the address in the settings stays', async () => {
  answerTerminals(hub, [createTerminal('one')]);
  await openTerminalTab(hub, 'one');
  await hearFromHub();
  await wait(100);

  hub.silentAddresses.add(hub.url);
  await liveThrough(15);
  expect(isAtOther(streamOf('one'))).toBe(true);
  connectTo('one');
  expect(useHubStore.getState().hubUrl).toBe(hub.url);
  expect(storage.getString(storageKeys.hubUrl)).toBe(hub.url);
});
