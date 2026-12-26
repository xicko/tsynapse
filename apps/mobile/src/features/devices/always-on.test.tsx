import type { Device, UpdateDeviceConfigInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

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

const choice = (name: string) => screen.getByRole('radio', { name });

test('the owner says that a computer may be off', async () => {
  await openApp(hub, '/devices/attic');
  await screen.findByText('Always on');
  expect(choice('Automatic')).toBeChecked();
  fireEvent.press(choice('No'));
  await waitFor(() => expect(choice('No')).toBeChecked());
  expect(await screen.findByText('It may be off, so nobody misses it.')).toBeOnTheScreen();
  const changes = () => hub.requests.filter(({ method }) => method === 'PATCH');
  await waitFor(() => expect(changes().map(({ body }) => body)).toEqual([{ alwaysOn: 'no' }]));
});

test.each([
  ['an older hub', { os: 'linux', config: {} }],
  ['the computer of the hub', { os: 'linux', hostsHub: true, config: { alwaysOn: 'automatic' } }],
  ['a phone', { os: 'android', config: { alwaysOn: 'automatic' } }],
] as const)('%s has no such setting', async (_, own) => {
  attic = createDevice({ id: 'attic', ...own });
  await openApp(hub, '/devices/attic');
  expect(await screen.findByRole('button', { name: 'Rename' })).toBeOnTheScreen();
  expect(screen.queryByText('Always on')).toBeNull();
});
