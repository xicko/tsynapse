import type { Node } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';
import { fireEvent, waitFor } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(() => Promise.resolve(true)),
}));

const hub = installFakeHub();

const gone: Node = {
  id: 'attic',
  name: 'attic.example.ts.net',
  displayName: 'attic',
  os: 'linux',
  arch: 'amd64',
  version: '0.1.0',
  capabilities: [],
  withheldCapabilities: [],
  connected: false,
  connectedAt: '2026-01-02T03:04:05Z',
  leftTailnet: true,
};

test('a computer that left the tailnet is listed last, and goes when it is removed', async () => {
  hub.answer('get', '/devices', { items: [createDevice()] });
  hub.answer('get', '/nodes', { items: [gone, { ...gone, id: 'phone', leftTailnet: false }] });
  hub.fail('get', '/devices/{deviceId}', 404, { detail: 'this device is not on the tailnet' });
  hub.answer('delete', '/nodes/{nodeId}', () => {
    hub.answer('get', '/nodes', { items: [] });
    return undefined;
  });
  const app = await openApp(hub, '/devices');
  expect(
    await screen.findByRole('heading', { name: 'No longer on the tailnet' }),
  ).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /^attic/ }));
  await waitFor(() => expect(app.getPathname()).toBe('/devices/attic'));
  fireEvent.press(await screen.findByRole('button', { name: 'Remove attic' }));
  await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  expect(confirm).toHaveBeenCalledWith(expect.objectContaining({ title: 'Remove attic?' }));
  await waitFor(() => expect(screen.queryByText('attic')).not.toBeOnTheScreen());
});
