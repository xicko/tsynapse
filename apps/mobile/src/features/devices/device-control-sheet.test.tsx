import type { Device } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { setStringAsync } from 'expo-clipboard';
import { Linking } from 'react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { openApp } from '@/testing/open-app';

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

const sheetToClose = () =>
  waitFor(() => expect(screen.queryAllByRole('button', { name: 'Copy IP' }).length).toBe(0));

async function openControls(shown: Device) {
  device = shown;
  const app = await openApp(hub, '/devices');
  fireEvent.press(await screen.findByRole('button', { name: `Control ${shown.displayName}` }));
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
  test('asks once, says how long it takes and closes the sheet', async () => {
    const waking = createGate();
    hub.respond('post', '/devices/{deviceId}/wake', async () => {
      await waking.pass();
      return new Response(null, { status: 202 });
    });
    await openControls(desk);
    fireEvent.press(button('Wake on LAN'));
    await waitFor(() => expect(button('Waking…')).toBeDisabled());
    fireEvent.press(button('Waking…'));
    waking.open();
    expect(await screen.findByText('Waking desk')).toBeOnTheScreen();
    expect(screen.getByText('It can take 30 to 60 seconds.')).toBeOnTheScreen();
    expect(hub.countOf('post', '/devices/{deviceId}/wake')).toBe(1);
    await sheetToClose();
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

test('details open from the sheet, and their own sheet does not offer them again', async () => {
  const app = await openControls(desk);
  fireEvent.press(button('Details'));
  await waitFor(() => expect(app.getPathname()).toBe('/devices/desk'));
  await sheetToClose();
  fireEvent.press(await screen.findByRole('button', { name: 'Control' }));
  expect(await screen.findByRole('button', { name: 'Copy IP' })).toBeOnTheScreen();
  noButton('Details');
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
