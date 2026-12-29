import type { Device } from '@tsynapse/api';
import { act, fireEvent, waitFor, within } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';
import { Linking } from 'react-native';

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

const rows = () => screen.getAllByRole('button', { name: /Show details$/ });
const row = (name: string) => screen.getByRole('button', { name: new RegExp(`^${name}, `) });
const names = () => rows().map(({ props }) => String(props['aria-label']));

async function openDevices() {
  const app = await openApp(hub, '/devices');
  await screen.findAllByRole('button', { name: /Show details$/ });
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

test('without a computer the header says in words how to add the first one', async () => {
  hub.answer('get', '/nodes', { items: [] });
  await openDevices();
  expect(screen.getByText('Add a computer')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^You: / })).toBeNull();
});

test('this device leads, then what is on, then what is off', async () => {
  devices = [desk, phone, createDevice({ id: 'mine', current: true })];
  await openDevices();
  expect(names()).toEqual([
    'mine, online. Show details',
    'phone, online, battery 82%, charging. Show details',
    'desk, offline. Show details',
  ]);
  expect(screen.getByText('2 of 3 online')).toBeOnTheScreen();
  for (const heading of ['This device', 'Online', 'Offline']) {
    expect(screen.getByRole('heading', { name: heading })).toBeOnTheScreen();
  }
  const { getByText } = within(row('mine'));
  for (const said of ['Online', 'Android', '· 192.0.2.10']) {
    expect(getByText(said)).toBeOnTheScreen();
  }
  expect(screen.getAllByText('· Battery sync off')).toHaveLength(1);
  expect(within(row('desk')).getByText('Never seen')).toBeOnTheScreen();
});

test.each([
  { of: /^desk, offline/, starts: 'A device turns off', chosen: 'desk' },
  { of: /^phone, online/, starts: 'A device turns on', chosen: 'phone' },
])('makes a rule that begins with “$starts”', async ({ of, starts, chosen }) => {
  await openDevices();
  fireEvent(screen.getByRole('button', { name: of }), 'accessibilityAction', {
    nativeEvent: { actionName: 'rule' },
  });
  expect(await screen.findByRole('radio', { name: starts })).toBeChecked();
  expect(screen.getByRole('radio', { name: chosen })).toBeChecked();
});

test('an owner is named only for a device of somebody else', async () => {
  devices = [
    createDevice({ id: 'mine', current: true }),
    phone,
    createDevice({ id: 'shared', ownerLogin: 'friend@example.com' }),
  ];
  await openDevices();
  const { getByText } = within(row('shared'));
  for (const said of ['friend@example.com', '· Android', '· 192.0.2.10']) {
    expect(getByText(said)).toBeOnTheScreen();
  }
  expect(screen.queryByText(/someone@example\.com/)).toBeNull();
});

test('devices of other people have a group of their own and are not counted', async () => {
  const theirs = { ownerLogin: 'friend@example.com', belongsToOther: true };
  devices = [
    phone,
    createDevice({ id: 'their-desk', os: 'windows', ...theirs }),
    createDevice({ id: 'their-phone', online: false, ...theirs }),
  ];
  await openDevices();
  expect(names()).toEqual([
    'phone, online, battery 82%, charging. Show details',
    'their-desk, online. Show details',
    'their-phone, offline. Show details',
  ]);
  expect(screen.getByRole('heading', { name: 'Other people' })).toBeOnTheScreen();
  expect(screen.getByText('1 of 1 online')).toBeOnTheScreen();
  expect(screen.getAllByText('friend@example.com')).toHaveLength(2);
  expect(screen.getByRole('button', { name: 'More for their-desk' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Open the screen of their-desk' })).toBeNull();
});

test('a computer without a battery does not say that its battery is left out', async () => {
  const config = { ...phone.config, batterySyncEnabled: false };
  const facts = { model: 'Mac mini', system: 'macOS 15.8', chosenName: 'mini', appVersion: '1' };
  devices = [
    createDevice({ id: 'mini', config, facts: { ...facts, kind: 'desktop' } }),
    createDevice({ id: 'box', os: 'linux', config }),
    createDevice({ id: 'book', config, facts: { ...facts, kind: 'laptop', model: 'MacBook' } }),
  ];
  await openDevices();
  for (const name of ['mini', 'box']) {
    expect(within(row(name)).queryByText(/Battery sync off/)).toBeNull();
  }
  expect(within(row('book')).getByText('· Battery sync off')).toBeOnTheScreen();
});

test('a device says what it is in the list and on its page', async () => {
  const facts = {
    kind: 'laptop',
    model: 'Test Book 14',
    system: 'macOS 12.7.6',
    chosenName: 'Reading corner',
    appVersion: '0.1.0',
  } as const;
  const book = createDevice({ id: 'book', os: 'macOS', facts });
  const away = createDevice({ id: 'away', online: false, facts });
  devices = [book, away];
  hub.answer('get', '/devices/{deviceId}', book);
  await openDevices();
  for (const name of ['book', 'away']) {
    expect(within(row(name)).getByText('Test Book 14')).toBeOnTheScreen();
    expect(within(row(name)).getByText('· macOS 12.7.6')).toBeOnTheScreen();
  }
  expect(within(row('away')).getByText(/^Seen /)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /^book, / }));
  fireEvent.press(await screen.findByRole('tab', { name: 'Facts' }));
  expect(await screen.findByText('Reading corner')).toBeOnTheScreen();
  expect(screen.getByText('macOS 12.7.6')).toBeOnTheScreen();
  expect(screen.getByText('0.1.0')).toBeOnTheScreen();
});

test('a key that runs out is said in the list and on the page', async () => {
  const keyExpiresAt = new Date(Date.now() + 8.5 * 86_400_000).toISOString();
  const book = createDevice({ id: 'book', os: 'macOS', keyExpiresAt });
  devices = [book, createDevice({ id: 'old', online: false, keyExpired: true })];
  const openURL = jest.spyOn(Linking, 'openURL').mockResolvedValue();
  await openDevices();
  expect(names()).toEqual([
    'book, online. Key expires in 9 days. Show details',
    'old, offline. Key expired. Show details',
  ]);
  expect(screen.getByText('Key expires in 9 days')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /^book, / }));
  expect(await screen.findByText(/^Key expires in 9 days\. Log in to Tailscale/)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Open the Tailscale console' }));
  expect(openURL).toHaveBeenCalledWith('https://login.tailscale.com/admin/machines');
});

test('a list that the hub could not renew says since when', async () => {
  const syncedAt = new Date(2026, 0, 2, 14, 5).toISOString();
  let outdated = true;
  hub.answer('get', '/devices', () => ({ items: devices, syncedAt, outdated }));
  await openDevices();
  expect(screen.getByText(/^Not updated since .*14:05\. The hub gets no answer/)).toBeOnTheScreen();
  await hub.connect();
  outdated = false;
  hub.publish({ type: 'devices.synced', data: undefined });
  await waitFor(() => expect(screen.queryByText(/^Not updated since/)).not.toBeOnTheScreen());
});

test('an empty tailnet says so', async () => {
  devices = [];
  await openApp(hub, '/devices');
  expect(await screen.findByText('No devices yet')).toBeOnTheScreen();
  expect(screen.queryByText(/online/)).toBeNull();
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
  expect(await screen.findByText('0 of 2 online')).toBeOnTheScreen();
});

test('the time since a device was seen moves on by itself', async () => {
  devices = [{ ...desk, lastSeenAt: new Date(Date.now() - 5 * 60_000).toISOString() }];
  await openDevices();
  expect(screen.getByText('Seen 5 min ago')).toBeOnTheScreen();
  await act(() => jest.advanceTimersByTimeAsync(60_000));
  expect(screen.getByText('Seen 6 min ago')).toBeOnTheScreen();
});

describe('details', () => {
  const openPhone = async () => {
    const app = await openDevices();
    fireEvent.press(screen.getByRole('button', { name: /^phone, / }));
    await waitFor(() => expect(app.getPathname()).toBe('/devices/phone'));
    fireEvent.press(await screen.findByRole('tab', { name: 'Facts' }));
    return app;
  };

  test('show at once what the list knew, formatted, with the raw answer on request', async () => {
    hub.answer('get', '/devices/{deviceId}', () => new Promise<never>(() => undefined));
    await openPhone();
    expect(screen.getByText('Network')).toBeOnTheScreen();
    expect(screen.getByText('192.0.2.10')).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Copy ADB' })).toBeOnTheScreen();
    expect(screen.queryByText(/"displayName"/)).toBeNull();

    fireEvent.press(screen.getByRole('button', { name: 'Raw data' }));
    expect(screen.getByText(/"displayName": "phone"/)).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name: 'Raw data' }));
    expect(screen.queryByText(/"displayName"/)).toBeNull();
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
    expect(await screen.findByText('Sent, last one 4 min ago')).toBeOnTheScreen();
    expect(screen.getByText('3 wait on the device')).toBeOnTheScreen();
    expect(screen.getByText('1 was left out')).toBeOnTheScreen();
  });

  test('say how a phone may send the codes that Android hides', async () => {
    const at = new Date().toISOString();
    const sender = { deviceId: 'phone', state: 'ok' as const, stateSince: at, lastHeardAt: at };
    hub.answer('get', '/notification-senders', {
      items: [{ ...sender, waiting: 0, leftOut: 0, codesHidden: true }],
    });
    await openPhone();
    expect(await screen.findByText('Hidden by Android')).toBeOnTheScreen();
    expect(screen.getByText('Open Notifications in tsynapse on that phone.')).toBeOnTheScreen();
    expect(
      screen.getByText(/appops set com.xicko.tsynapse RECEIVE_SENSITIVE_NOTIFICATIONS allow/),
    ).toBeOnTheScreen();
  });

  test('open from a direct link and follow the events of that device', async () => {
    await openApp(hub, '/devices/desk?tab=facts');
    expect(await screen.findByText('00:00:5e:00:53:01')).toBeOnTheScreen();
    expect(screen.queryByText('Battery')).toBeNull();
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
    expect(screen.queryByRole('button', { name: /^phone, / })).toBeNull();
  });
});
