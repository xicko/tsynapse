import { fireEvent, screen } from '@testing-library/react-native';

import { ownerAgrees } from '@/lock/authenticate';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

jest.mock('@/lock/authenticate', () => ({
  ...jest.requireActual<object>('@/lock/authenticate'),
  ownerAgrees: jest.fn(() => Promise.resolve(true)),
}));

const hub = installFakeHub();
const path = '/devices/{deviceId}/access';
const desk = createDevice({ id: 'desk', os: 'linux', current: true, ownerLogin: 'me@example.com' });
const pixel = createDevice({
  id: 'pixel',
  displayName: 'pixel',
  os: 'android',
  online: false,
  ownerLogin: 'me@example.com',
});
const lost = createDevice({
  ...pixel,
  accessTaken: { at: '2026-01-02T03:04:05Z', by: 'desk' },
});
const button = (name: string | RegExp) => screen.findByRole('button', { name });
const done = () => new Response(null, { status: 204 });

async function openPhone(device = pixel) {
  hub.answer('get', '/devices', { items: [desk, device] });
  hub.answer('get', '/devices/{deviceId}', device);
  hub.answer('get', '/adb/connections', { items: [] });
  hub.answer('get', '/nodes', { items: [] });
  await openApp(hub, `/devices/${device.id}`);
  await button('Copy IP');
}

test('takes the access of a phone that is off after a yes', async () => {
  hub.respond('delete', path, done);
  await openPhone();
  fireEvent.press(await button(/^Take its access away/));
  expect(await screen.findByText(/^It gets no messages and approves nothing/)).toBeOnTheScreen();
  expect(hub.countOf('delete', path)).toBe(0);
  hub.answer('get', '/devices', { items: [desk, lost] });
  hub.answer('get', '/devices/{deviceId}', lost);
  fireEvent.press(await button('Take away'));
  expect(await button(/^Give its access back, Taken away on desk/)).toBeOnTheScreen();
  expect(hub.countOf('delete', path)).toBe(1);
});

test('keeps the access when nobody proves to be the owner', async () => {
  jest.mocked(ownerAgrees).mockResolvedValueOnce(false);
  await openPhone();
  fireEvent.press(await button(/^Take its access away/));
  fireEvent.press(await button('Take away'));
  expect(await button(/^Take its access away/)).toBeOnTheScreen();
  expect(hub.countOf('delete', path)).toBe(0);
});

test('gives the access back, and says why it did not work', async () => {
  hub.fail('put', path, 403, { detail: 'The access of this device was taken away.' });
  await openPhone(lost);
  fireEvent.press(await button(/^Give its access back/));
  fireEvent.press(await button('Give back'));
  expect(await screen.findByText('pixel still has no access')).toBeOnTheScreen();
  expect(screen.getByText('The access of this device was taken away.')).toBeOnTheScreen();
  expect(hub.countOf('put', path)).toBe(1);
});

test('locks tsynapse on a lost phone, and says what the phone answered', async () => {
  const lockPath = '/devices/{deviceId}/app-lock';
  const askedAt = '2026-01-02T03:04:05Z';
  hub.respond('post', lockPath, () => new Response(null, { status: 202 }));
  await openPhone();
  const row = await button('Lock tsynapse there, The rest of the phone stays open');
  const asked = { ...pixel, appLock: { state: 'asked' as const, askedAt, askedBy: 'desk' } };
  hub.answer('get', '/devices/{deviceId}', asked);
  fireEvent.press(row);
  expect(await button(/^Lock tsynapse there, Asked. It locks when/)).toBeOnTheScreen();
  expect(hub.countOf('post', lockPath)).toBe(1);

  hub.answer('get', '/devices/{deviceId}', {
    ...pixel,
    appLock: { ...asked.appLock, state: 'open', answeredAt: askedAt },
  });
  fireEvent.press(await button(/^Lock tsynapse there/));
  expect(await button(/It has no screen lock, so it stays open$/)).toBeOnTheScreen();
});

test('says why tsynapse was not locked there', async () => {
  hub.fail('post', '/devices/{deviceId}/app-lock', 409, { detail: 'It needs Android.' });
  await openPhone();
  fireEvent.press(await button(/^Lock tsynapse there/));
  expect(await screen.findByText('pixel was not asked to lock tsynapse')).toBeOnTheScreen();
  expect(screen.getByText('It needs Android.')).toBeOnTheScreen();
});

test.each([
  ['this phone itself', { ...pixel, current: true }, false],
  ['the phone of somebody else', { ...pixel, ownerLogin: 'other@example.com' }, true],
  ['a computer', { ...pixel, os: 'linux' }, false],
])('offers no access for %s', async (_, device, rings) => {
  await openPhone(createDevice(device));
  expect(screen.queryByRole('button', { name: /access/ })).toBeNull();
  expect(screen.queryByRole('button', { name: /^Lock/ })).toBeNull();
  expect(screen.queryByRole('button', { name: /^Ring/ }) !== null).toBe(rings);
});

test('an iPhone cannot ring and can lose its access', async () => {
  await openPhone(createDevice({ ...pixel, os: 'iOS' }));
  expect(await button(/^Take its access away/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^(Ring|Lock)/ })).toBeNull();
});
