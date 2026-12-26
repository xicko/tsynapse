import { fireEvent, screen } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
const path = '/devices/{deviceId}/ring';
const pixel = createDevice({ id: 'pixel', displayName: 'pixel', os: 'android' });
const button = (name: string | RegExp) => screen.findByRole('button', { name });

async function openControls(device = pixel) {
  hub.answer('get', '/devices', { items: [device] });
  hub.answer('get', '/devices/{deviceId}', device);
  hub.answer('get', '/adb/connections', { items: [] });
  hub.answer('get', '/nodes', { items: [] });
  await openApp(hub, '/devices');
  fireEvent(await button(new RegExp(`^${device.displayName}, `)), 'longPress');
  await screen.findByRole('switch', { name: 'Battery sync' });
}

test('rings a phone and stops it', async () => {
  hub.respond('post', path, () => new Response(null, { status: 202 }));
  hub.respond('delete', path, () => new Response(null, { status: 204 }));
  await openControls();
  fireEvent.press(await button(/^Ring to find it/));
  fireEvent.press(await button(/^Stop ringing/));
  expect(await button(/^Ring to find it/)).toBeOnTheScreen();
  expect(hub.countOf('post', path)).toBe(1);
  expect(hub.countOf('delete', path)).toBe(1);
});

test('lets the light blink instead', async () => {
  hub.respond('post', path, () => new Response(null, { status: 202 }));
  await openControls();
  fireEvent.press(await button('Blink without a sound'));
  expect(await button(/^Stop blinking/)).toBeOnTheScreen();
});

test('says why a device cannot ring', async () => {
  hub.fail('post', path, 409, { detail: 'this device cannot ring' });
  await openControls();
  fireEvent.press(await button(/^Ring to find it/));
  expect(await screen.findByText('pixel was not asked')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Stop/ })).toBeNull();
});

test.each([
  ['this phone', createDevice({ ...pixel, current: true })],
  ['a computer', createDevice({ id: 'desk', displayName: 'desk', os: 'linux' })],
])('does not ring %s', async (_, device) => {
  await openControls(device);
  expect(screen.queryByRole('button', { name: /^Ring to find it/ })).toBeNull();
});
