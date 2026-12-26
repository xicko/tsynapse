import type { Device } from '@tsynapse/api';
import { fireEvent, screen } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const card = { macAddress: '00:00:5e:00:53:01' };
const asleep = { id: 'desk', os: 'windows', online: false };
const desk = createDevice({ ...asleep, config: card });
const row = /^Tile in the quick settings/;

async function openControls(device: Device) {
  hub.answer('get', '/devices', { items: [device] });
  hub.answer('get', '/devices/{deviceId}', device);
  await openApp(hub, '/devices');
  const name = new RegExp(`^${device.displayName}, `);
  fireEvent(await screen.findByRole('button', { name }), 'longPress');
  await screen.findByRole('switch', { name: 'Battery sync' });
}

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/adb/connections', { items: [] });
  hub.answer('get', '/nodes', { items: [] });
});

test('chooses the computer that the tile wakes', async () => {
  await openControls(desk);
  expect(screen.getByText('Wake desk from there')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: row }));
  expect(await screen.findByText('It wakes desk')).toBeOnTheScreen();
  expect(phone.calls).toContain('tile for desk');
});

test('says how to add the tile when Android does not offer it', async () => {
  phone.tileOutcome = 'by-hand';
  await openControls(desk);
  fireEvent.press(screen.getByRole('button', { name: row }));
  expect(await screen.findByText('The tile is for desk now')).toBeOnTheScreen();
  expect(screen.getByText(/press the pencil/)).toBeOnTheScreen();
});

test.each([
  ['without a known network card', createDevice(asleep)],
  ['of another person', { ...desk, belongsToOther: true }],
  ['that runs the hub', { ...desk, hostsHub: true }],
])('offers no tile for a computer %s', async (_, device) => {
  await openControls(device);
  expect(screen.queryByRole('button', { name: row })).toBeNull();
});
