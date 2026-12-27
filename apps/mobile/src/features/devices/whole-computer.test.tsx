import { act, screen, waitFor } from 'expo-router/testing-library';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
const loading = 'Loading the device…';
const pass = (time: number) => act(() => jest.advanceTimersByTimeAsync(time));

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('a computer and its program are asked for together, and shown together', async () => {
  const [device, nodes] = [createGate(), createGate()];
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/jobs', { items: [] });
  hub.answer('get', '/notification-senders', { items: [] });
  hub.answer('get', '/devices/{deviceId}', async () => {
    await device.pass();
    return createDevice({ id: 'desk', os: 'linux' });
  });
  hub.answer('get', '/nodes', async () => {
    await nodes.pass();
    return { items: [] };
  });
  await openApp(hub, '/devices/desk');
  await waitFor(() => expect([device.wasReached(), nodes.wasReached()]).toEqual([true, true]));

  device.open();
  await pass(200);
  expect(screen.getByText(loading)).toBeOnTheScreen();
  nodes.open();
  await pass(100);
  expect(screen.queryByText(loading)).toBeNull();
  expect(screen.getByText('Copy IP')).toBeOnTheScreen();
});
