import { fireEvent, waitFor } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const name = 'Say when this phone is in use';

async function openPage(current: boolean) {
  const device = createDevice({ current });
  hub.answer('get', '/devices', { items: [device] });
  hub.answer('get', '/devices/{deviceId}', device);
  hub.answer('get', '/adb/connections', { items: [] });
  hub.answer('get', '/nodes', { items: [] });
  await openApp(hub, '/devices/phone?tab=settings');
  await screen.findByRole('switch', { name: 'Online and offline alerts' });
}

beforeEach(resetPhone);

test('this phone says nothing until its owner turns it on', async () => {
  phone.state = { ...phone.state, mirrorAllowed: true };
  await openPage(true);
  const telling = screen.getByRole('switch', { name });
  expect(telling).not.toBeChecked();
  fireEvent.press(telling);
  await waitFor(() => expect(telling).toBeChecked());
  expect(phone.tellsUse).toBe(true);
  expect(screen.getByText(/while it is unlocked$/)).toBeOnTheScreen();
  fireEvent.press(telling);
  await waitFor(() => expect(phone.tellsUse).toBe(false));
});

test('without access to the notifications it says what it can do', async () => {
  phone.state = { ...phone.state, mirrorAllowed: false };
  phone.tellsUse = true;
  await openPage(true);
  expect(await screen.findByText(/while this app is open$/)).toBeOnTheScreen();
});

test('another device has no such switch', async () => {
  await openPage(false);
  expect(screen.queryByRole('switch', { name })).toBeNull();
});
