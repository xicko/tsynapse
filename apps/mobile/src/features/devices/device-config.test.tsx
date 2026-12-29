import type { Device, NetworkCard, UpdateDeviceConfigInputBody } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { openApp } from '@/testing/open-app';
import { closeSheet } from '@/testing/open-shell-tab';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { originOfMacAddress } from './mac-address';

const hub = installFakeHub();
let phone: Device;

const batterySync = () => screen.getByRole('switch', { name: 'Battery sync' });
const alerts = () => screen.getByRole('switch', { name: 'Alerts' });
const syncIsOff = () => screen.queryByText('· Battery sync off') !== null;

const changes = () =>
  hub.requests.filter(({ method }) => method === 'PATCH').map(({ body }) => body);

function store({ body }: FakeRequest) {
  phone = { ...phone, config: { ...phone.config, ...(body as UpdateDeviceConfigInputBody) } };
  return phone.config;
}

beforeEach(() => {
  phone = createDevice();
  hub.answer('get', '/devices', () => ({ items: [phone] }));
  hub.answer('get', '/devices/{deviceId}', () => phone);
  hub.answer('patch', '/devices/{deviceId}/config', store);
});

afterEach(restoreWindow);

async function wantPhoneControl(offered: boolean) {
  fireEvent.press(screen.getByRole('tab', { name: 'Now' }));
  await screen.findByRole('button', { name: 'Copy IP' });
  const isOffered = screen.queryByRole('button', { name: 'Phone control' }) !== null;
  expect(isOffered).toBe(offered);
  fireEvent.press(screen.getByRole('tab', { name: 'Settings' }));
  await screen.findByRole('button', { name: 'Rename' });
}

async function openControls() {
  resizeWindow(1280);
  await openApp(hub, '/devices');
  fireEvent.press(await screen.findByRole('button', { name: /^phone, / }));
  fireEvent.press(await screen.findByRole('tab', { name: 'Settings' }));
  await screen.findByRole('switch', { name: 'Alerts' });
}

test('a change shows at once on the page and in the list, and sends only that field', async () => {
  const saving = createGate();
  hub.answer('patch', '/devices/{deviceId}/config', async (request) => {
    await saving.pass();
    return store(request);
  });
  await openControls();
  expect(syncIsOff()).toBe(false);

  fireEvent.press(batterySync());
  await waitFor(() => expect(saving.wasReached()).toBe(true));
  expect(batterySync()).not.toBeChecked();
  expect(batterySync()).toBeBusy();
  expect(alerts()).toBeChecked();
  expect(alerts()).not.toBeBusy();
  expect(syncIsOff()).toBe(true);

  saving.open();
  await waitFor(() => expect(batterySync()).not.toBeBusy());
  expect(batterySync()).not.toBeChecked();
  expect(syncIsOff()).toBe(true);
  expect(changes()).toEqual([{ batterySyncEnabled: false }]);
});

test('a device gets a name of its own, suggested by the device, and loses it again', async () => {
  phone = createDevice({ facts: { kind: 'phone', chosenName: 'Pocket phone' } });
  hub.answer('patch', '/devices/{deviceId}/config', (request) => {
    const config = store(request);
    phone = { ...phone, displayName: config.name || 'phone' };
    return config;
  });
  await openControls();
  fireEvent.press(screen.getByRole('button', { name: 'Rename' }));
  expect(await screen.findByText(/^Automatic: phone, from Tailscale\./)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Use “Pocket phone”, its own name' }));
  expect(await screen.findByText('Renamed')).toBeOnTheScreen();
  expect(await screen.findByRole('button', { name: /^Pocket phone, / })).toBeOnTheScreen();

  fireEvent.press(await screen.findByRole('button', { name: 'Rename' }));
  fireEvent.press(await screen.findByRole('button', { name: 'Use automatic' }));
  expect(await screen.findByRole('button', { name: /^phone, / })).toBeOnTheScreen();
  expect(changes()).toEqual([{ name: 'Pocket phone' }, { name: '' }]);
});

test('a refused change goes back and says why, without undoing another change', async () => {
  await openControls();
  const refusing = createGate();
  hub.respond('patch', '/devices/{deviceId}/config', async (request) => {
    if (typeof request.body === 'object' && request.body && 'alertsEnabled' in request.body) {
      return Response.json(store(request));
    }
    await refusing.pass();
    return new Response('{"detail":"this device is locked"}', {
      status: 409,
      headers: { 'content-type': 'application/problem+json' },
    });
  });
  fireEvent.press(batterySync());
  fireEvent.press(alerts());
  await waitFor(() => expect(alerts()).not.toBeChecked());
  expect(batterySync()).not.toBeChecked();
  refusing.open();

  expect((await screen.findAllByText('this device is locked')).length).toBeGreaterThan(0);
  await waitFor(() => expect(batterySync()).toBeChecked());
  await waitFor(() => expect(alerts()).not.toBeBusy());
  expect(alerts()).not.toBeChecked();
  expect(syncIsOff()).toBe(false);
  expect(phone.config).toMatchObject({ batterySyncEnabled: true, alertsEnabled: false });
});

test('a list that was read before the change does not undo it', async () => {
  await openControls();
  await hub.connect();
  const before = phone;
  const reading = createGate();
  hub.answer('get', '/devices', async () => {
    await reading.pass();
    return { items: [before] };
  });
  hub.publish({ type: 'device.updated', data: { deviceId: 'phone' } });
  await waitFor(() => expect(reading.wasReached()).toBe(true));

  hub.answer('get', '/devices', () => new Promise<never>(() => undefined));
  fireEvent.press(batterySync());
  await waitFor(() => expect(phone.config.batterySyncEnabled).toBe(false));
  reading.open();
  await waitFor(() => expect(batterySync()).not.toBeBusy());
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  expect(syncIsOff()).toBe(true);
});

test('quick changes of one switch are sent in order and end with the last one', async () => {
  await openControls();
  const saving = createGate();
  hub.answer('patch', '/devices/{deviceId}/config', async (request) => {
    await saving.pass();
    return store(request);
  });
  fireEvent.press(batterySync());
  await waitFor(() => expect(batterySync()).not.toBeChecked());
  fireEvent.press(batterySync());
  await waitFor(() => expect(batterySync()).toBeChecked());
  fireEvent.press(batterySync());
  await waitFor(() => expect(batterySync()).not.toBeChecked());
  expect(changes()).toHaveLength(1);
  saving.open();
  await waitFor(() => expect(batterySync()).not.toBeBusy());
  expect(changes()).toEqual([
    { batterySyncEnabled: false },
    { batterySyncEnabled: true },
    { batterySyncEnabled: false },
  ]);
  expect(batterySync()).not.toBeChecked();
});

test('a hub that stops answering gets the change when it is back', async () => {
  await openControls();
  hub.answer('patch', '/devices/{deviceId}/config', () => new Promise<never>(() => undefined));
  fireEvent.press(batterySync());
  await act(() => jest.advanceTimersByTimeAsync(19_000));
  expect(batterySync()).toBeBusy();
  expect(syncIsOff()).toBe(true);
  await act(() => jest.advanceTimersByTimeAsync(2_000));
  expect(screen.getByText('Waits for the hub')).toBeOnTheScreen();
  expect(batterySync()).not.toBeBusy();
  expect(batterySync()).not.toBeChecked();
  hub.answer('patch', '/devices/{deviceId}/config', ({ body }) => {
    phone = { ...phone, config: { ...phone.config, ...(body as object) } };
    return phone.config;
  });
  await act(() => jest.advanceTimersByTimeAsync(24_000));
  expect(screen.queryByText('Waits for the hub')).toBeNull();
  expect(batterySync()).not.toBeChecked();
});

test('a change made elsewhere reaches the open page', async () => {
  await openControls();
  await hub.connect();
  phone = { ...phone, config: { ...phone.config, alertsEnabled: false } };
  hub.publish({ type: 'device.updated', data: { deviceId: 'phone' } });
  await waitFor(() => expect(alerts()).not.toBeChecked());
});

describe('the ADB port', () => {
  async function openPort(current = 'ADB port, Not set') {
    await openControls();
    fireEvent.press(screen.getByRole('button', { name: current }));
    return screen.findByLabelText('ADB port');
  }
  const save = () => fireEvent.press(screen.getByRole('button', { name: 'Save' }));

  test.each(['', '0', '65536', '55.5', '-1', 'abc', '0x10'])('%s is not sent', async (typed) => {
    fireEvent.changeText(await openPort(), typed);
    save();
    expect(screen.getByText('Enter a port from 1 to 65535.')).toBeOnTheScreen();
    expect(changes()).toEqual([]);
  });

  test('is saved, opens the shell button and can be removed again', async () => {
    fireEvent.changeText(await openPort(), ' 5555 ');
    save();
    expect(await screen.findByText('ADB port saved')).toBeOnTheScreen();
    expect(changes()).toEqual([{ adbPort: 5555 }]);
    await wantPhoneControl(true);

    fireEvent.press(screen.getByRole('button', { name: 'ADB port, 5555, typed by you' }));
    expect(await screen.findByDisplayValue('5555')).toBeOnTheScreen();
    hub.answer('patch', '/devices/{deviceId}/config', () => {
      phone = createDevice();
      return phone.config;
    });
    fireEvent.press(screen.getByRole('button', { name: 'Remove' }));
    expect(await screen.findByText('ADB port removed')).toBeOnTheScreen();
    expect(changes().at(-1)).toEqual({ adbPort: 0 });
    await wantPhoneControl(false);
  });

  test('a refusal stays next to the field and keeps what was typed', async () => {
    const field = await openPort();
    hub.fail('patch', '/devices/{deviceId}/config', 422, {
      detail: 'validation failed',
      errors: [{ location: 'body.adbPort', message: 'expected number <= 65535' }],
    });
    fireEvent.changeText(field, '5555');
    save();
    expect(await screen.findByText('expected number <= 65535')).toBeOnTheScreen();
    expect(screen.getByDisplayValue('5555')).toBeOnTheScreen();
  });

  test('saved after its sheet was closed leaves the sheet of another device alone', async () => {
    const tablet = createDevice({ id: 'tablet' });
    hub.answer('get', '/devices', () => ({ items: [phone, tablet] }));
    const field = await openPort();
    const saving = createGate();
    hub.answer('patch', '/devices/{deviceId}/config', async (request) => {
      await saving.pass();
      return store(request);
    });
    fireEvent.changeText(field, '5555');
    save();
    await waitFor(() => expect(saving.wasReached()).toBe(true));
    await closeSheet('adb-port-sheet');

    hub.answer('get', '/devices/{deviceId}', () => tablet);
    fireEvent.press(screen.getByRole('button', { name: /^tablet, / }));
    fireEvent.press(await screen.findByRole('tab', { name: 'Settings', selected: false }));
    fireEvent.press(await screen.findByRole('button', { name: 'ADB port, Not set' }));
    fireEvent.changeText(await screen.findByLabelText('ADB port'), '41');
    saving.open();
    expect(await screen.findByText('ADB port saved')).toBeOnTheScreen();
    await act(() => jest.advanceTimersByTimeAsync(1_000));
    expect(screen.getByLabelText('ADB port').props.value).toBe('41');
    expect(changes()).toEqual([{ adbPort: 5555 }]);
  });

  test('is found by itself, and a typed one can be given up for it', async () => {
    const foundAdbPort = {
      port: 40_123,
      source: 'device' as const,
      wirelessDebugging: false,
      foundAt: '2026-01-02T03:04:05Z',
    };
    phone = createDevice({ foundAdbPort, config: { adbPort: 5555 } });
    await openPort('ADB port, 5555, typed by you');
    expect(screen.getByText(/Automatic: 40123. Reported by the phone./)).toBeOnTheScreen();
    hub.answer('patch', '/devices/{deviceId}/config', () => {
      phone = createDevice({ foundAdbPort });
      return phone.config;
    });
    fireEvent.press(screen.getByRole('button', { name: 'Use automatic' }));
    expect(await screen.findByText('ADB port is automatic again')).toBeOnTheScreen();
    expect(
      await screen.findByRole('button', { name: /^ADB port, 40123, reported by the phone since / }),
    ).toBeOnTheScreen();
    await wantPhoneControl(true);
  });

  test('offers the ports that a computer already uses for this device', async () => {
    hub.answer('get', '/adb/connections', {
      items: [
        { nodeId: 'desk', serial: '192.0.2.10:40123', state: 'device' },
        { nodeId: 'laptop', serial: '192.0.2.10:40123', state: 'offline' },
        { nodeId: 'desk', serial: '192.0.2.99:5555', state: 'device' },
        { nodeId: 'desk', serial: 'USB0123', state: 'device' },
      ],
    });
    await openPort();
    fireEvent.press(await screen.findByRole('button', { name: /^Use 40123/ }));
    expect(screen.getAllByRole('button', { name: /^Use / })).toHaveLength(1);
    await waitFor(() => expect(changes()).toEqual([{ adbPort: 40_123 }]));
  });
});

test('a MAC address is saved in one form, however it was typed', async () => {
  phone = createDevice({ os: 'windows' });
  await openControls();
  fireEvent.press(
    screen.getByRole('button', { name: 'MAC address, Not set, Wake on LAN needs it' }),
  );
  const field = await screen.findByLabelText('MAC address');
  fireEvent.changeText(field, '00-00-5E');
  fireEvent.press(screen.getByRole('button', { name: 'Save' }));
  expect(screen.getByText(/Enter 12 hex digits/)).toBeOnTheScreen();
  fireEvent.changeText(field, '00005E-005301');
  fireEvent.press(screen.getByRole('button', { name: 'Save' }));
  expect(await screen.findByText('MAC address saved')).toBeOnTheScreen();
  expect(changes()).toEqual([{ macAddress: '00:00:5e:00:53:01' }]);
});

describe('a MAC address that was found', () => {
  const found: NetworkCard = {
    macAddress: '00:00:5e:00:53:07',
    name: 'Ethernet',
    medium: 'wired',
    source: 'computer',
    lastSeenAt: '2026-01-02T03:04:05Z',
  };

  test('is used until another one is typed, and is used again after that', async () => {
    phone = createDevice({ os: 'windows', networkCards: [found] });
    await openControls();
    fireEvent.press(screen.getByRole('button', { name: 'MAC address, 00:00:5e:00:53:07' }));
    const field = await screen.findByLabelText('MAC address');
    expect(field.props.value).toBe('');
    expect(
      screen.getByText(
        'Automatic: 00:00:5e:00:53:07. Reported by the computer (Ethernet). It is used while nothing is typed here.',
      ),
    ).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Use automatic' })).toBeNull();
    fireEvent.changeText(field, '00:00:5e:00:53:01');
    fireEvent.press(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('MAC address saved')).toBeOnTheScreen();

    fireEvent.press(await screen.findByRole('button', { name: 'MAC address, 00:00:5e:00:53:01' }));
    expect(
      await screen.findByText(/It is not used, because another one is typed here/),
    ).toBeOnTheScreen();
    hub.answer('patch', '/devices/{deviceId}/config', () => {
      phone = createDevice({ os: 'windows', networkCards: [found] });
      return phone.config;
    });
    fireEvent.press(screen.getByRole('button', { name: 'Use automatic' }));
    expect(await screen.findByText('MAC address is automatic again')).toBeOnTheScreen();
    expect(changes().at(-1)).toEqual({ macAddress: '' });
    expect(
      await screen.findByRole('button', { name: 'MAC address, 00:00:5e:00:53:07' }),
    ).toBeOnTheScreen();
  });

  test.each([
    [{ config: { macAddress: '00:00:5e:00:53:01' }, networkCards: [found] }, 'Typed by you'],
    [{ networkCards: [found] }, 'Reported by the computer (Ethernet)'],
    [{ networkCards: [{ ...found, name: undefined }] }, 'Reported by the computer'],
    [
      { networkCards: [{ ...found, source: 'neighbour' as const }] },
      'Found by another computer on its network',
    ],
    [{ networkCards: [] }, undefined],
    [{}, undefined],
  ])('says where it came from: %j', (device, origin) => {
    expect(originOfMacAddress(createDevice(device))).toBe(origin);
  });
});
