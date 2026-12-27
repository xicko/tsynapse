import type { Device } from '@tsynapse/api';
import { within } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { clockOf } from '@/time/format-time';

const hub = installFakeHub();
const minute = 60_000;

function answerWith(device: Device) {
  hub.answer('get', '/devices', { items: [device] });
  hub.answer('get', '/devices/{deviceId}', device);
}

test('the mark comes and goes while the list is open', async () => {
  answerWith(createDevice({ id: 'desk', os: 'macOS' }));
  await openApp(hub, '/devices');
  await screen.findByRole('button', { name: /^desk, online\./ });
  expect(screen.queryByText(/In use now/)).toBeNull();

  answerWith(createDevice({ id: 'desk', os: 'macOS', inUseSince: new Date().toISOString() }));
  hub.publish({ type: 'device.updated', data: { deviceId: 'desk' } });
  const row = within(await screen.findByRole('button', { name: /^desk, online, in use now\./ }));
  expect(row.getByText('In use now')).toBeOnTheScreen();
  expect(row.queryByText('Online')).toBeNull();

  answerWith(createDevice({ id: 'desk', os: 'macOS' }));
  hub.publish({ type: 'device.updated', data: { deviceId: 'desk' } });
  await screen.findByRole('button', { name: /^desk, online\./ });
  expect(screen.queryByText(/In use now/)).toBeNull();
});

test('the page says that it is in use and since when', async () => {
  const began = new Date(Date.now() - minute);
  answerWith(createDevice({ id: 'desk', os: 'macOS', inUseSince: began.toISOString() }));
  await openApp(hub, '/devices/desk?tab=facts');
  expect(await screen.findByText('In use since')).toBeOnTheScreen();
  expect(screen.getByText('In use now')).toBeOnTheScreen();
  expect(screen.getByText(new RegExp(`${clockOf(began)}$`))).toBeOnTheScreen();
  expect(screen.queryByText('Online')).toBeNull();
});

test('a device that nobody uses says nothing about it', async () => {
  answerWith(createDevice({ id: 'desk', os: 'macOS' }));
  await openApp(hub, '/devices/desk?tab=facts');
  expect(await screen.findByText('Last seen')).toBeOnTheScreen();
  expect(screen.getByText('Online')).toBeOnTheScreen();
  expect(screen.queryByText('In use since')).toBeNull();
});
