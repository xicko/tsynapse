import type { Device, UpdateDeviceConfigInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { sheetToClose } from '@/testing/sheet-to-close';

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

const press = (name: string, role: 'button' | 'radio' = 'button') =>
  fireEvent.press(screen.getByRole(role, { name }));
const chosen = (name: string) => screen.getByRole('radio', { name });
const changes = () =>
  hub.requests.filter(({ method }) => method === 'PATCH').map(({ body }) => body);

async function openPage() {
  await openApp(hub, '/devices/attic?tab=settings');
  expect(await screen.findByRole('radio', { name: 'Ask me first' })).toBeChecked();
}

test('agents use a device without a question only after the owner agreed', async () => {
  await openPage();
  press('Use it without asking', 'radio');
  await screen.findByText('Let agents use attic?');
  press('Cancel');
  await sheetToClose('Let agents use attic?');
  expect(chosen('Ask me first')).toBeChecked();
  expect(changes()).toEqual([]);

  press('Use it without asking', 'radio');
  await screen.findByText('Let agents use attic?');
  press('Allow');
  await waitFor(() => expect(chosen('Use it without asking')).toBeChecked());
  await waitFor(() => expect(changes()).toEqual([{ agentUse: 'allow' }]));
});

test('closing a device for agents asks nothing', async () => {
  await openPage();
  press('Nothing', 'radio');
  await waitFor(() => expect(chosen('Nothing')).toBeChecked());
  await waitFor(() => expect(changes()).toEqual([{ agentUse: 'never' }]));
});

test('a device that may not allow it hears why, and nothing changes', async () => {
  hub.fail('patch', '/devices/{deviceId}/config', 403, {
    detail: 'only a phone or tablet can allow this',
  });
  await openPage();
  press('Use it without asking', 'radio');
  await screen.findByText('Let agents use attic?');
  press('Allow');
  await waitFor(() =>
    expect(screen.getAllByText('only a phone or tablet can allow this')).not.toHaveLength(0),
  );
  expect(chosen('Ask me first')).toBeChecked();
});

test.each([
  ['an older hub', { config: {} }],
  ['a device of another person', { config: { agentUse: 'ask' }, belongsToOther: true }],
] as const)('%s has no such setting', async (_, own) => {
  attic = createDevice({ id: 'attic', os: 'linux', ...own });
  await openApp(hub, '/devices/attic?tab=settings');
  expect(await screen.findByRole('button', { name: 'Rename' })).toBeOnTheScreen();
  expect(screen.queryByText('What agents may do')).toBeNull();
});

test('a device that may not allow more offers only less, and says why', async () => {
  hub.answer('get', '/approvers', {
    mayApprove: true,
    because: 'no-phone',
    trustRefusal: 'only a phone or tablet can allow this. TSYN_TRUST_FROM on the hub changes that',
    items: [],
  });
  await openPage();
  expect(await screen.findByText(/Only a phone or tablet can allow this/)).toBeOnTheScreen();
  expect(screen.queryByRole('radio', { name: 'Use it without asking' })).toBeNull();
  expect(chosen('Nothing')).toBeOnTheScreen();
});
