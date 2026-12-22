import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import * as Expo from 'expo';
import { Linking } from 'react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

jest.mock('expo', () => ({
  ...jest.requireActual<typeof Expo>('expo'),
  reloadAppAsync: jest.fn(() => Promise.resolve()),
}));

const hub = installFakeHub();
const mine = createDevice({
  id: 'mine',
  current: true,
  battery: { level: 55, charging: false, measuredAt: '2026-01-02T03:04:05Z' },
});

beforeEach(() => {
  hub.answer('get', '/devices', { items: [createDevice({ id: 'other' }), mine] });
  hub.answer('get', '/devices/{deviceId}', mine);
});

afterEach(() => jest.restoreAllMocks());

test('shows the device in your hand and changes only that one', async () => {
  hub.answer('patch', '/devices/{deviceId}/config', { ...mine.config, batterySyncEnabled: false });
  const app = await openApp(hub, '/app-control');
  expect(await screen.findByText('mine')).toBeOnTheScreen();
  expect(screen.getByText('55%')).toBeOnTheScreen();
  expect(screen.queryByText('other')).toBeNull();
  fireEvent.press(screen.getByRole('switch', { name: 'Battery sync' }));
  await waitFor(() => expect(hub.countOf('patch', '/devices/mine/config')).toBe(1));
  fireEvent.press(screen.getByRole('button', { name: 'Details' }));
  await waitFor(() => expect(app.getPathname()).toBe('/devices/mine'));
});

test('a device that the hub does not list yet is explained', async () => {
  hub.answer('get', '/devices', { items: [createDevice()] });
  await openApp(hub, '/app-control');
  expect(await screen.findByText('This device is not listed yet')).toBeOnTheScreen();
});

test('the app can be reloaded and its settings opened while the hub fails', async () => {
  const openSettings = jest.spyOn(Linking, 'openSettings').mockResolvedValue();
  hub.fail('get', '/devices', 500, { detail: 'the database is away' });
  await openApp(hub, '/app-control');
  expect(await screen.findByText('the database is away')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Open app settings' }));
  expect(openSettings).toHaveBeenCalledTimes(1);
  fireEvent.press(screen.getByRole('button', { name: 'Reload' }));
  expect(Expo.reloadAppAsync).toHaveBeenCalledTimes(1);
});
