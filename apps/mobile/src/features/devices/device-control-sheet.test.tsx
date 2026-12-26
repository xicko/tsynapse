import type { Device } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { setStringAsync } from 'expo-clipboard';
import { Linking } from 'react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { openApp } from '@/testing/open-app';

import { wayToScreen } from './show-controls';

jest.mock('expo-clipboard', () => ({ setStringAsync: jest.fn() }));

const copy = jest.mocked(setStringAsync);
const hub = installFakeHub();
let device: Device;

const desk = createDevice({
  id: 'desk',
  os: 'windows',
  online: false,
  config: { macAddress: '00:00:5e:00:53:01' },
});

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const noButton = (name: string | RegExp) =>
  expect(screen.queryByRole('button', { name })).toBeNull();

async function openControls(shown: Device) {
  device = shown;
  const app = await openApp(hub, '/devices');
  const row = await screen.findByRole('button', { name: new RegExp(`^${shown.displayName}, `) });
  fireEvent(row, 'longPress');
  await screen.findByRole('switch', { name: 'Battery sync' });
  return app;
}

beforeEach(() => {
  copy.mockReset().mockResolvedValue(true);
  hub.answer('get', '/devices', () => ({ items: [device] }));
  hub.answer('get', '/devices/{deviceId}', () => device);
  hub.answer('get', '/adb/connections', { items: [] });
  hub.answer('get', '/nodes', { items: [] });
});

afterEach(() => jest.restoreAllMocks());

describe('wake', () => {
  const startedAt = '2026-01-02T03:04:05Z';

  test('asks once, waits in the open sheet and says when the device is on', async () => {
    const waking = createGate();
    hub.respond('post', '/devices/{deviceId}/wake', async () => {
      await waking.pass();
      device = { ...desk, lastWake: { startedAt, cameOnline: false, sure: true } };
      return new Response(null, { status: 202 });
    });
    await openControls(desk);
    fireEvent.press(button('Wake on LAN'));
    await waitFor(() => expect(button('Waking…')).toBeDisabled());
    fireEvent.press(button('Waking…'));
    waking.open();
    expect(await screen.findByText('Waking desk')).toBeOnTheScreen();
    expect(
      await screen.findByText('Waiting for desk to come online. It can take up to 3 minutes.'),
    ).toBeOnTheScreen();
    expect(button('Waking…')).toBeDisabled();
    expect(hub.countOf('post', '/devices/{deviceId}/wake')).toBe(1);

    await hub.connect();
    const finishedAt = '2026-01-02T03:04:43Z';
    device = {
      ...desk,
      online: true,
      lastWake: { startedAt, finishedAt, cameOnline: true, sure: true },
    };
    hub.publish({ type: 'device.updated', data: { deviceId: 'desk' } });
    expect(
      await screen.findByText(/^The last wake worked: desk was online after 38 s\. It is on\./),
    ).toBeOnTheScreen();
    expect(screen.queryByText('Wake on LAN')).not.toBeOnTheScreen();
  });

  test.each([
    ['windows', 'Windows', 'fetch { run }'],
    ['linux', 'macOS or Linux', 'fetch | sh'],
  ])('a computer that is on offers the way to turn it off: %s', async (os, chosen, command) => {
    hub.answer('get', '/install-commands', { unix: 'fetch | sh', windows: 'fetch { run }' });
    await openControls({ ...desk, os, online: true });
    expect(screen.queryByText('Wake on LAN')).not.toBeOnTheScreen();
    fireEvent.press(button('Shut down, restart, sleep or lock'));
    expect(await screen.findByText(command)).toBeOnTheScreen();
    expect(screen.getByRole('radio', { name: chosen })).toBeChecked();
  });

  test('a computer of somebody else is left alone', async () => {
    const own = createDevice({ id: 'own', current: true, ownerLogin: 'one@example.com' });
    hub.answer('get', '/devices', () => ({ items: [own, device] }));
    await openControls({ ...desk, online: true, ownerLogin: 'two@example.com' });
    expect(screen.queryByText('Wake on LAN')).not.toBeOnTheScreen();
    expect(screen.queryByText('Shut down, restart, sleep or lock')).not.toBeOnTheScreen();
  });

  test.each([{ current: true }, { hostsHub: true }])(
    'neither this computer nor the one of the hub is asked for it: %j',
    async (place) => {
      await openControls({ ...desk, online: true, ...place });
      expect(screen.queryByText('Shut down, restart, sleep or lock')).not.toBeOnTheScreen();
    },
  );

  test.each([
    [true, /^desk did not come online within 3 minutes. The packets were sent on its own network/],
    [
      false,
      /^desk did not come online within 3 minutes. No computer that is on shares its network/,
    ],
  ])('says that the device stayed off, sure of its network: %s', async (sure, text) => {
    await openControls({
      ...desk,
      lastWake: { startedAt, finishedAt: '2026-01-02T03:07:05Z', cameOnline: false, sure },
    });
    expect(screen.getByText(text)).toBeOnTheScreen();
    expect(button('Wake on LAN')).toBeEnabled();
  });

  test('an old hub does not say how it ended', async () => {
    hub.respond('post', '/devices/{deviceId}/wake', () => new Response(null, { status: 202 }));
    await openControls(desk);
    fireEvent.press(button('Wake on LAN'));
    expect(await screen.findByText('Waking desk')).toBeOnTheScreen();
    await waitFor(() => expect(button('Wake on LAN')).toBeEnabled());
  });

  test.each([
    [403, 'wake-on-LAN is turned off in the settings'],
    [404, 'this device is not on the tailnet'],
    [422, 'this device has no MAC address yet'],
    [429, 'this device was woken less than a minute ago'],
    [502, 'the node could not send the packet'],
    [503, 'no connected node can send wake-on-LAN packets'],
    [504, 'the node did not answer in time'],
  ])('refused with %s says why and can be tried again', async (status, detail) => {
    hub.fail('post', '/devices/{deviceId}/wake', status, { detail });
    await openControls(desk);
    fireEvent.press(button('Wake on LAN'));
    expect(await screen.findByText('Could not wake desk')).toBeOnTheScreen();
    await waitFor(() => expect(screen.getAllByText(detail).length).toBe(2));
    expect(button('Wake on LAN')).toBeEnabled();
    expect(hub.countOf('post', '/devices/{deviceId}/wake')).toBe(1);
  });

  test('is offered for a computer that found its own address', async () => {
    await openControls(
      createDevice({
        id: 'desk',
        os: 'windows',
        online: false,
        networkCards: [
          {
            macAddress: '00:00:5e:00:53:07',
            medium: 'wired',
            source: 'computer',
            lastSeenAt: '2026-01-02T03:04:05Z',
          },
        ],
      }),
    );
    expect(button('Wake on LAN')).toBeEnabled();
    expect(button('MAC address: 00:00:5e:00:53:07')).toBeOnTheScreen();
  });

  test('without an answer does not claim that the device sleeps on', async () => {
    hub.answer('post', '/devices/{deviceId}/wake', () => new Promise<never>(() => undefined));
    await openControls(desk);
    fireEvent.press(button('Wake on LAN'));
    await act(() => jest.advanceTimersByTimeAsync(21_000));
    expect(screen.getByText('Wake not confirmed')).toBeOnTheScreen();
    expect(button('Wake on LAN')).toBeEnabled();
  });

  test.each([
    ['a computer without a MAC address', { os: 'linux' }],
    ['a phone', { os: 'android', config: { macAddress: '00:00:5e:00:53:01' } }],
    [
      'the device in your hand',
      { os: 'macOS', current: true, config: { macAddress: '00:00:5e:00:53:01' } },
    ],
  ])('is not offered for %s', async (_, overrides) => {
    await openControls(createDevice(overrides));
    noButton('Wake on LAN');
  });
});

test('the address is copied and a refusal of the system shows', async () => {
  await openControls(desk);
  fireEvent.press(button('Copy IP'));
  expect(await screen.findByRole('button', { name: 'Copied' })).toBeOnTheScreen();
  expect(copy).toHaveBeenCalledWith('192.0.2.10');
  await act(() => jest.advanceTimersByTimeAsync(2_500));

  copy.mockRejectedValue(new Error('denied'));
  fireEvent.press(button('Copy IP'));
  expect(await screen.findByRole('button', { name: 'Could not copy' })).toBeOnTheScreen();
});

test('details open from the sheet and have the same controls', async () => {
  const app = await openControls(desk);
  fireEvent.press(button('Details'));
  await waitFor(() => expect(app.getPathname()).toBe('/devices/desk'));
  await waitFor(() => noButton('Details'));
  expect(button('Copy IP')).toBeOnTheScreen();
  expect(button('Wake on LAN')).toBeOnTheScreen();
});

describe('the usual action in the list', () => {
  const list = async (shown: Device) => {
    device = shown;
    return openApp(hub, '/devices');
  };

  test('wakes a computer that is off, once, without opening anything', async () => {
    const waking = createGate();
    hub.respond('post', '/devices/{deviceId}/wake', async () => {
      await waking.pass();
      return new Response(null, { status: 202 });
    });
    const app = await list(desk);
    fireEvent.press(await screen.findByRole('button', { name: 'Wake desk' }));
    await waitFor(() => expect(button('Waking desk')).toBeDisabled());
    waking.open();
    expect(await screen.findByText('Waking desk')).toBeOnTheScreen();
    expect(hub.countOf('post', '/devices/{deviceId}/wake')).toBe(1);
    expect(app.getPathname()).toBe('/devices');
  });

  test('opens the shell of a phone and the screen of a computer', async () => {
    const openUrl = jest.spyOn(Linking, 'openURL').mockResolvedValue();
    await list(createDevice({ id: 'desk', os: 'windows' }));
    fireEvent.press(await screen.findByRole('button', { name: 'Open the screen of desk' }));
    await waitFor(() => expect(openUrl).toHaveBeenCalledWith(expect.stringMatching(/^rdp:/)));
    screen.unmount();

    const app = await list(createDevice({ config: { adbPort: 5555 } }));
    fireEvent.press(await screen.findByRole('button', { name: 'Phone control of phone' }));
    await waitFor(() => expect(app.getPathname()).toBe('/shell'));
  });

  test.each([
    ['a phone without a port', {}],
    ['a phone that is off', { online: false, config: { adbPort: 5555 } }],
    ['a computer that is off and has no address', { os: 'linux', online: false }],
    ['a server', { os: 'linux' }],
  ])('shows the controls of %s', async (_, overrides) => {
    await list(createDevice(overrides));
    fireEvent.press(await screen.findByRole('button', { name: 'Control phone' }));
    expect(await screen.findByRole('switch', { name: 'Battery sync' })).toBeOnTheScreen();
  });
});

describe('remote desktop', () => {
  test.each([
    ['windows', 'rdp://full%20address=s:192.0.2.10:3389'],
    ['macOS', 'vnc://192.0.2.10'],
  ])('on %s opens the link of its client', async (os, url) => {
    const openUrl = jest.spyOn(Linking, 'openURL').mockResolvedValue();
    await openControls(createDevice({ os }));
    fireEvent.press(button('Open Remote Desktop'));
    await waitFor(() => expect(openUrl).toHaveBeenCalledWith(url));
  });

  describe('of a computer that is off', () => {
    const startedAt = '2026-01-02T03:04:05Z';
    const wakes = () =>
      hub.respond('post', '/devices/{deviceId}/wake', () => {
        device = { ...desk, lastWake: { startedAt, cameOnline: false, sure: true } };
        return new Response(null, { status: 202 });
      });
    const comesOn = () => {
      const lastWake = { startedAt, finishedAt: startedAt, cameOnline: true, sure: true };
      device = { ...desk, online: true, lastWake };
      hub.publish({ type: 'device.updated', data: { deviceId: 'desk' } });
    };

    test('wakes it once, waits and opens the link when it is on', async () => {
      const openUrl = jest.spyOn(Linking, 'openURL').mockClear().mockResolvedValue();
      wakes();
      await openControls(desk);
      await hub.connect();
      fireEvent.press(button('Wake and open Remote Desktop'));
      expect(await screen.findByText(/Then its screen opens by itself\.$/)).toBeOnTheScreen();
      expect(openUrl).not.toHaveBeenCalled();
      comesOn();
      await waitFor(() => expect(openUrl).toHaveBeenCalledWith(expect.stringMatching(/^rdp:/)));
      expect(openUrl).toHaveBeenCalledTimes(1);
      expect(hub.countOf('post', '/devices/{deviceId}/wake')).toBe(1);
    });

    test('opens nothing after Cancel', async () => {
      const openUrl = jest.spyOn(Linking, 'openURL').mockClear().mockResolvedValue();
      wakes();
      await openControls(desk);
      await hub.connect();
      fireEvent.press(button('Wake and open Remote Desktop'));
      fireEvent.press(await screen.findByRole('button', { name: 'Cancel' }));
      comesOn();
      expect(await screen.findByRole('button', { name: 'Open Remote Desktop' })).toBeEnabled();
      expect(openUrl).not.toHaveBeenCalled();
    });

    test('starts at once when the menu of the device asked for it', async () => {
      wakes();
      device = desk;
      await openApp(hub, '/devices');
      await screen.findByRole('button', { name: /^desk, / });
      act(() => wayToScreen(desk, { hubAddress: hub.url, screens: ['windows'] })?.open());
      expect(await screen.findByText(/Then its screen opens by itself\.$/)).toBeOnTheScreen();
      expect(hub.countOf('post', '/devices/{deviceId}/wake')).toBe(1);
    });
  });

  test('without a client says what to install', async () => {
    jest.spyOn(Linking, 'openURL').mockRejectedValue(new Error('no app'));
    await openControls(createDevice({ os: 'windows' }));
    fireEvent.press(button('Open Remote Desktop'));
    expect(await screen.findByText('No remote desktop app')).toBeOnTheScreen();
    expect(screen.getByText('Install one that opens rdp links.')).toBeOnTheScreen();
  });

  test('is not offered for the other kinds', async () => {
    await openControls(createDevice({ os: 'linux' }));
    noButton('Open Remote Desktop');
  });
});
