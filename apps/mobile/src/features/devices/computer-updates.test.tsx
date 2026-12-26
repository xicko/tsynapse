import type { Node } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { ComputerSection } from './computer-section';

const hub = installFakeHub();

const desk: Node = {
  id: 'node-1',
  name: 'desk.example.ts.net',
  displayName: 'desk',
  os: 'linux',
  arch: 'amd64',
  version: '0.1.0',
  capabilities: [],
  withheldCapabilities: [],
  connected: true,
  connectedAt: '2026-01-02T03:04:05Z',
};

const follow = () => screen.queryByRole('switch', { name: 'Update by itself' });

async function show(update: Node['update'], node: Partial<Node> = {}) {
  hub.answer('get', '/nodes', { items: [{ ...desk, ...node, ...(update ? { update } : {}) }] });
  renderWithHub(hub, <ComputerSection device={{ id: 'node-1' }} now={Date.now()} />);
  await screen.findByText('tsynapse on this computer');
}

test('a computer that runs the version of the hub is not talked about', async () => {
  await show({ state: 'current', automatic: true });
  expect(follow()).toBeChecked();
  expect(screen.queryByText(/updat(es|ing) |failed/i)).toBeNull();
});

test('a hub without programs shows nothing about updates', async () => {
  await show(undefined);
  expect(follow()).toBeNull();
});

test('says that a computer updates, or what it waits for', async () => {
  await show({ state: 'updating', automatic: true });
  expect(screen.getByText('Updating')).toBeOnTheScreen();
  await hub.connect();
  const update = { state: 'waiting', reason: 'a terminal is open', automatic: true } as const;
  hub.answer('get', '/nodes', { items: [{ ...desk, update }] });
  hub.publish({ type: 'node.updated', data: { nodeId: 'node-1' } });
  expect(await screen.findByText('Updates when nothing runs there')).toBeOnTheScreen();
  expect(screen.getByText('A terminal is open.')).toBeOnTheScreen();
});

test('a computer that is away updates when it is back', async () => {
  await show({ state: 'waiting', automatic: true }, { connected: false });
  expect(screen.getByText('Updates when it is connected again')).toBeOnTheScreen();
});

test('says why an update failed', async () => {
  await show({ state: 'failed', reason: 'the new version did not link', automatic: true });
  expect(screen.getByText('Update failed: the new version did not link')).toBeOnTheScreen();
});

test('says what a person has to do where nothing updates by itself', async () => {
  await show({ state: 'manual', reason: 'this node came with the desktop app' });
  expect(screen.getByText('Does not update by itself')).toBeOnTheScreen();
  expect(screen.getByText('This node came with the desktop app.')).toBeOnTheScreen();
  expect(follow()).toBeNull();
});

test('updates that were turned off on the computer cannot be turned on here', async () => {
  await show({ state: 'off' });
  expect(screen.getByText('Updates were turned off there')).toBeOnTheScreen();
  expect(follow()).toBeNull();
});

test('a person holds a computer on its version', async () => {
  await show({ state: 'waiting', automatic: true });
  hub.answer('put', '/nodes/{nodeId}/updates', () => {
    hub.answer('get', '/nodes', {
      items: [{ ...desk, update: { state: 'off', automatic: false } }],
    });
    return undefined;
  });
  fireEvent.press(screen.getByRole('switch', { name: 'Update by itself' }));
  await waitFor(() => expect(follow()).not.toBeChecked());
  expect(screen.getByText('It stays on its version')).toBeOnTheScreen();
  expect(hub.requests.find(({ method }) => method === 'PUT')).toMatchObject({
    path: '/nodes/node-1/updates',
    body: { automatic: false },
  });
});

test('a refusal is shown and the switch stays as it was', async () => {
  await show({ state: 'current', automatic: true });
  hub.fail('put', '/nodes/{nodeId}/updates', 403, { detail: 'this device has no login' });
  fireEvent.press(screen.getByRole('switch', { name: 'Update by itself' }));
  expect(await screen.findByText('Not changed')).toBeOnTheScreen();
  expect(follow()).toBeChecked();
});
