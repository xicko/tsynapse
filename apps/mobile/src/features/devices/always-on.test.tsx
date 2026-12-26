import type { Device, UpdateDeviceConfigInputBody } from '@tsynapse/api';
import { fireEvent, screen } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
let attic: Device;

beforeEach(() => {
  attic = createDevice({ id: 'attic', os: 'linux', config: { alwaysOn: 'automatic' } });
  hub.answer('get', '/devices', () => ({ items: [attic] }));
  hub.answer('get', '/devices/{deviceId}', () => attic);
  hub.answer('patch', '/devices/{deviceId}/config', ({ body }) => {
    attic = { ...attic, config: { ...attic.config, ...(body as UpdateDeviceConfigInputBody) } };
    return attic.config;
  });
});

const row = (chosen: string) =>
  screen.findByRole('button', { name: new RegExp(`^Always on, ${chosen}`) });

test('the owner says that a computer may be off', async () => {
  await openApp(hub, '/devices/attic');
  fireEvent.press(await row('Automatic'));
  expect(await screen.findByRole('radio', { name: /^Automatic/ })).toBeChecked();
  fireEvent.press(screen.getByRole('radio', { name: /^No/ }));
  fireEvent.press(screen.getByRole('button', { name: 'Save' }));
  expect(await row('No')).toBeOnTheScreen();
  const changes = hub.requests.filter(({ method }) => method === 'PATCH').map(({ body }) => body);
  expect(changes).toEqual([{ alwaysOn: 'no' }]);
});

test.each([
  ['an older hub', { os: 'linux', config: {} }],
  ['the computer of the hub', { os: 'linux', hostsHub: true, config: { alwaysOn: 'automatic' } }],
  ['a phone', { os: 'android', config: { alwaysOn: 'automatic' } }],
] as const)('%s has no such setting', async (_, own) => {
  attic = createDevice({ id: 'attic', ...own });
  await openApp(hub, '/devices/attic');
  expect(await screen.findByRole('button', { name: 'Rename' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Always on/ })).toBeNull();
});
