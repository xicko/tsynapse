import type { Device } from '@tsynapse/api';
import { within } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { clockOf } from '@/time/format-time';

import { onlookersOf } from './onlookers';

const hub = installFakeHub();
const minute = 60_000;

function answerWith(device: Device) {
  hub.answer('get', '/devices', { items: [device] });
  hub.answer('get', '/devices/{deviceId}', device);
}

const began = new Date(Date.now() - minute);
const controlled = createDevice({
  id: 'desk',
  os: 'macOS',
  controlledBy: [{ deviceId: 'laptop', name: 'laptop', way: 'vnc', since: began.toISOString() }],
});
const said = `Controlled by laptop since ${clockOf(began)}`;

test('the mark in the list says the same words to a screen reader, and goes with the viewer', async () => {
  answerWith(controlled);
  await openApp(hub, '/devices');
  const row = await screen.findByRole('button', {
    name: new RegExp(`^desk, online\\. ${said}\\.`),
  });
  expect(within(row).getByTestId('controlled', { includeHiddenElements: true })).toBeOnTheScreen();

  answerWith(createDevice({ id: 'desk', os: 'macOS' }));
  hub.publish({ type: 'device.updated', data: { deviceId: 'desk' } });
  await screen.findByRole('button', { name: /^desk, online\. Show details/ });
  expect(screen.queryByTestId('controlled', { includeHiddenElements: true })).toBeNull();
});

test('the page of the device says who controls it and since when', async () => {
  answerWith(controlled);
  await openApp(hub, '/devices/desk');
  expect(await screen.findByText(said)).toBeOnTheScreen();
});

test.each([
  [{ way: 'vnc', name: '203.0.113.9' }, 'Controlled by 203.0.113.9'],
  [{ way: 'remote-desktop' }, 'Controlled by an unknown device'],
  [{ way: 'scrcpy', name: 'laptop', onlyWatches: true }, 'Watched by laptop'],
  [{ way: 'vnc', deviceId: 'desk', name: 'desk' }, 'Controlled through a tunnel'],
] as const)('%o is said as %s', (onlooker, text) => {
  const device = createDevice({ id: 'desk', controlledBy: [onlooker] });
  expect(onlookersOf(device, Date.now())).toEqual([text]);
});
