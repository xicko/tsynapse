import type { Device } from '@tsynapse/api';
import { act, fireEvent, waitFor, within } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
let devices: Device[] = [];

const phone = createDevice({
  id: 'phone',
  battery: { level: 82, charging: true, measuredAt: '2026-01-02T03:04:05Z' },
  config: { adbPort: 5555, batterySyncEnabled: false },
});
const desk = createDevice({
  id: 'desk',
  os: 'windows',
  online: false,
  lastSeenAt: undefined,
  config: { macAddress: '00:00:5e:00:53:01' },
});

const names = () =>
  screen.getAllByRole('link').map((link) => String(link.props.accessibilityLabel));

async function openDevices() {
  const app = await openApp(hub, '/devices');
  await screen.findAllByRole('link');
  return app;
}

beforeEach(() => {
  devices = [phone, desk];
  hub.answer('get', '/devices', () => ({ items: devices }));
  hub.answer('get', '/devices/{deviceId}', ({ path }) => {
    const found = devices.find(({ id }) => path.endsWith(id));
    if (!found) throw new Error(`no device at ${path}`);
    return found;
  });
});

test('each card shows what matters for its kind of device', async () => {
  await openDevices();
  expect(names()).toEqual([
    'phone, online, battery 82%, charging. Show details',
    'desk, offline. Show details',
  ]);
  const [phoneCard, deskCard] = screen.getAllByRole('link');
  if (!phoneCard || !deskCard) throw new Error('a card is missing');
  expect(within(phoneCard).getByText('ADB: 192.0.2.10:5555')).toBeOnTheScreen();
  expect(within(phoneCard).getByText('Battery sync off')).toBeOnTheScreen();
  expect(within(phoneCard).queryByText(/MAC/)).toBeNull();
  expect(within(deskCard).getByText('MAC: 00:00:5e:00:53:01')).toBeOnTheScreen();
  expect(within(deskCard).getByText('Seen: Never')).toBeOnTheScreen();
  expect(within(deskCard).queryByText(/ADB/)).toBeNull();
});

test('the filter shows the devices that are online or offline', async () => {
  await openDevices();
  expect(screen.getByText('1 online · 2 shown')).toBeOnTheScreen();
  expect(screen.getByRole('radio', { name: 'All' })).toBeChecked();

  fireEvent.press(screen.getByRole('radio', { name: 'Offline' }));
  expect(names()).toEqual(['desk, offline. Show details']);
  expect(screen.getByRole('radio', { name: 'Offline' })).toBeChecked();
  expect(screen.getByRole('radio', { name: 'All' })).not.toBeChecked();

  fireEvent.press(screen.getByRole('radio', { name: 'Online' }));
  expect(names()).toEqual([expect.stringContaining('phone')]);
});

test('a filter without a match says so, and an empty tailnet says something else', async () => {
  devices = [phone];
  await openDevices();
  fireEvent.press(screen.getByRole('radio', { name: 'Offline' }));
  expect(screen.getByText('No matching devices')).toBeOnTheScreen();

  devices = [];
  await hub.connect();
  expect(await screen.findByText('No devices yet')).toBeOnTheScreen();
  expect(screen.queryByRole('radio')).toBeNull();
});

test('a refused list explains itself and can be tried again', async () => {
  hub.fail('get', '/devices', 500, { detail: 'the database is away' });
  await openApp(hub, '/devices');
  expect(await screen.findByText('Failed to load devices')).toBeOnTheScreen();
  expect(screen.getByText('the database is away')).toBeOnTheScreen();
  hub.answer('get', '/devices', { items: devices });
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  expect(await screen.findByText('phone')).toBeOnTheScreen();
});

test('an update of one device arrives through its event', async () => {
  await openDevices();
  await hub.connect();
  devices = [{ ...phone, online: false, battery: undefined }, desk];
  hub.publish({ type: 'device.updated', data: { deviceId: 'phone' } });
  expect(await screen.findByText('0 online · 2 shown')).toBeOnTheScreen();
});

test('the time since a device was seen moves on by itself', async () => {
  devices = [{ ...desk, lastSeenAt: new Date(Date.now() - 5 * 60_000).toISOString() }];
  await openDevices();
  expect(screen.getByText('Seen: 5m ago')).toBeOnTheScreen();
  await act(() => jest.advanceTimersByTimeAsync(60_000));
  expect(screen.getByText('Seen: 6m ago')).toBeOnTheScreen();
});

describe('details', () => {
  const openPhone = async () => {
    const app = await openDevices();
    fireEvent.press(screen.getByRole('link', { name: /^phone/ }));
    await waitFor(() => expect(app.getPathname()).toBe('/devices/phone'));
    return app;
  };

  test('show at once what the list knew, formatted, with the raw answer on request', async () => {
    hub.answer('get', '/devices/{deviceId}', () => new Promise<never>(() => undefined));
    await openPhone();
    expect(screen.getByText('Network')).toBeOnTheScreen();
    expect(screen.getByText('2001:db8::10')).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Copy ADB' })).toBeOnTheScreen();
    expect(screen.queryByText(/"displayName"/)).toBeNull();

    fireEvent.press(screen.getByRole('button', { name: 'Show raw' }));
    expect(screen.getByText(/"displayName": "phone"/)).toBeOnTheScreen();
    expect(screen.queryByText('Network')).toBeNull();
    fireEvent.press(screen.getByRole('button', { name: 'Show formatted' }));
    expect(screen.getByText('Network')).toBeOnTheScreen();
  });

  test('say whether the device still sends its notifications', async () => {
    const now = Date.now();
    hub.answer('get', '/notification-senders', {
      items: [
        {
          deviceId: 'phone',
          state: 'ok',
          stateSince: '2026-01-02T03:04:05Z',
          waiting: 3,
          leftOut: 1,
          lastShownAt: new Date(now - 4 * 60_000).toISOString(),
          lastHeardAt: new Date(now).toISOString(),
        },
      ],
    });
    await openPhone();
    expect(await screen.findByText('Sent to the hub, last one 4m ago')).toBeOnTheScreen();
    expect(screen.getByText('3 wait on the device')).toBeOnTheScreen();
    expect(screen.getByText('1 was left out')).toBeOnTheScreen();
  });

  test('open from a direct link and follow the events of that device', async () => {
    await openApp(hub, '/devices/desk');
    expect(await screen.findByText('Not reported')).toBeOnTheScreen();
    expect(screen.getByText('00:00:5e:00:53:01')).toBeOnTheScreen();
    await hub.connect();
    devices = [phone, { ...desk, config: { ...desk.config, macAddress: '00:00:5e:00:53:02' } }];
    hub.publish({ type: 'device.updated', data: { deviceId: 'desk' } });
    expect(await screen.findByText('00:00:5e:00:53:02')).toBeOnTheScreen();
  });

  test('a device that left the tailnet gives a way back', async () => {
    const app = await openPhone();
    await hub.connect();
    devices = [desk];
    hub.fail('get', '/devices/{deviceId}', 404, { detail: 'this device is not on the tailnet' });
    hub.publish({ type: 'devices.synced', data: undefined });
    expect(await screen.findByText('Device not found')).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name: 'Go to devices' }));
    await waitFor(() => expect(app.getPathname()).toBe('/devices'));
    expect(screen.queryByRole('link', { name: /^phone/ })).toBeNull();
  });
});
