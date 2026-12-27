import type { Settings } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer } from '@/features/agents/testing/fake-agents';
import { withChange, type SettingsChange } from '@/features/settings/settings-change';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
const desk = createDevice({ id: 'desk', os: 'linux' });
let saved: Settings;

const open = () => openApp(hub, '/devices/desk?tab=settings');
const choice = (name: string) => screen.getByRole('radio', { name });
const sent = () => hub.requests.filter(({ method }) => method === 'PATCH').map(({ body }) => body);

beforeEach(() => {
  saved = {
    alertsEnabled: true,
    wakeEnabled: true,
    updatedAt: '2026-01-02T03:04:05Z',
    agentPolicies: {},
    agentPolicyExceptions: {},
  };
  hub.answer('get', '/settings', () => saved);
  hub.answer('patch', '/settings', ({ body }) => {
    saved = withChange(saved, body as SettingsChange);
    return saved;
  });
  hub.answer('get', '/devices', { items: [desk] });
  hub.answer('get', '/devices/{deviceId}', desk);
  hub.answer('get', '/nodes', { items: [computer('desk')] });
});

test('one computer gets a choice of its own, and loses it again', async () => {
  await open();
  expect(await screen.findByRole('radio', { name: 'Like all others' })).toBeChecked();
  fireEvent.press(choice('Only read'));
  await waitFor(() => expect(saved.agentPolicyExceptions).toEqual({ desk: 'read_only' }));
  await waitFor(() => expect(choice('Only read')).toBeChecked());
  fireEvent.press(choice('Like all others'));
  await waitFor(() => expect(saved.agentPolicyExceptions).toEqual({}));
  await waitFor(() => expect(choice('Like all others')).toBeChecked());
  expect(sent()).toEqual([
    { agentPolicyExceptions: { desk: 'read_only' } },
    { agentPolicyExceptions: { desk: 'default' } },
  ]);
});

test('a computer without agents has no such choice, unless it still has one', async () => {
  hub.answer('get', '/nodes', { items: [computer('desk', { capabilities: ['battery'] })] });
  await open();
  expect(await screen.findByRole('button', { name: 'Rename' })).toBeOnTheScreen();
  expect(screen.queryByRole('radio', { name: 'Like all others' })).toBeNull();
  await hub.connect();
  saved = { ...saved, agentPolicyExceptions: { desk: 'auto' } };
  hub.publish({ type: 'settings.updated', data: undefined });
  expect(await screen.findByRole('radio', { name: 'Auto, with a safety check' })).toBeChecked();
});
