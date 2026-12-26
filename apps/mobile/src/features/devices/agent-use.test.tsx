import type { Device, UpdateDeviceConfigInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
let attic: Device;

beforeEach(() => {
  attic = createDevice({ id: 'attic', os: 'linux', config: { agentUse: 'ask' } });
  hub.answer('get', '/devices', () => ({ items: [attic] }));
  hub.answer('get', '/devices/{deviceId}', () => attic);
  hub.answer('patch', '/devices/{deviceId}/config', ({ body }) => {
    attic = { ...attic, config: { ...attic.config, ...(body as UpdateDeviceConfigInputBody) } };
    return attic.config;
  });
});

const row = (use: string) =>
  screen.findByRole('button', { name: new RegExp(`^What agents may do, ${use}`) });
const press = (name: string | RegExp, role: 'button' | 'radio' = 'button') =>
  fireEvent.press(screen.getByRole(role, { name }));
const changes = () =>
  hub.requests.filter(({ method }) => method === 'PATCH').map(({ body }) => body);

async function openChoice() {
  await openApp(hub, '/devices/attic');
  fireEvent.press(await row('Ask me first'));
  expect(await screen.findByRole('radio', { name: /^Ask me first/ })).toBeChecked();
}

test('the owner lets agents use a device without a question', async () => {
  await openChoice();
  press(/^Use it without asking/, 'radio');
  press('Save');
  expect(await row('Use it without asking')).toBeOnTheScreen();
  expect(changes()).toEqual([{ agentUse: 'allow' }]);
});

test('a device that may not allow it hears why, and nothing changes', async () => {
  hub.fail('patch', '/devices/{deviceId}/config', 403, {
    detail: 'only a phone or tablet can allow this',
  });
  await openChoice();
  press(/^Use it without asking/, 'radio');
  press('Save');
  await waitFor(() => expect(screen.getAllByRole('alert').length).toBeGreaterThan(0));
  expect(screen.getAllByText('only a phone or tablet can allow this')).not.toHaveLength(0);
  expect(attic.config.agentUse).toBe('ask');
});

test.each([
  ['an older hub', { config: {} }],
  ['a device of another person', { config: { agentUse: 'ask' }, belongsToOther: true }],
] as const)('%s has no such setting', async (_, own) => {
  attic = createDevice({ id: 'attic', os: 'linux', ...own });
  await openApp(hub, '/devices/attic');
  expect(await screen.findByRole('button', { name: 'Rename' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^What agents may do/ })).toBeNull();
});
