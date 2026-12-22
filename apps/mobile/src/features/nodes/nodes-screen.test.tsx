import type { Node } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { NodesScreen } from './nodes-screen';

const hub = installFakeHub();

const desktop: Node = {
  id: 'node-1',
  name: 'desk',
  os: 'linux',
  arch: 'amd64',
  version: '0.1.0',
  capabilities: ['battery', 'wake'],
  withheldCapabilities: [],
  connected: true,
  connectedAt: '2026-01-02T03:04:05Z',
};

test('says it is loading, then lists the computers', async () => {
  hub.answer('get', '/nodes', { items: [desktop] });
  renderWithHub(hub, <NodesScreen />);
  expect(screen.getByText('Loading computers…')).toBeOnTheScreen();
  expect(await screen.findByText('desk')).toBeOnTheScreen();
  expect(screen.getByText('battery, wake')).toBeOnTheScreen();
  expect(screen.getByText('Connected')).toBeOnTheScreen();
});

test('explains an empty list', async () => {
  hub.answer('get', '/nodes', { items: [] });
  renderWithHub(hub, <NodesScreen />);
  expect(await screen.findByText('No computers yet')).toBeOnTheScreen();
});

test('shows what the hub said about a failure and retries', async () => {
  hub.fail('get', '/nodes', 500, { detail: 'the database is away' });
  renderWithHub(hub, <NodesScreen />);
  expect(await screen.findByText('Could not load computers')).toBeOnTheScreen();
  expect(screen.getByText('the database is away')).toBeOnTheScreen();
  hub.answer('get', '/nodes', { items: [desktop] });
  fireEvent.press(screen.getByText('Retry'));
  expect(await screen.findByText('desk')).toBeOnTheScreen();
});

test('refetches when a computer changes', async () => {
  hub.answer('get', '/nodes', { items: [desktop] });
  renderWithHub(hub, <NodesScreen />);
  await screen.findByText('Connected');
  await hub.connect();
  hub.answer('get', '/nodes', { items: [{ ...desktop, connected: false }] });
  hub.publish({ type: 'node.updated', data: { nodeId: 'node-1' } });
  expect(await screen.findByText('Not connected')).toBeOnTheScreen();
});

test('keeps the list when a refetch fails', async () => {
  hub.answer('get', '/nodes', { items: [desktop] });
  renderWithHub(hub, <NodesScreen />);
  await screen.findByText('desk');
  await hub.connect();
  const before = hub.countOf('get', '/nodes');
  hub.fail('get', '/nodes', 500, { detail: 'the database is away' });
  hub.publish({ type: 'node.updated', data: { nodeId: 'node-1' } });
  expect(await screen.findByText(/the database is away/)).toBeOnTheScreen();
  expect(screen.getByText('desk')).toBeOnTheScreen();
  await waitFor(() => expect(hub.countOf('get', '/nodes')).toBe(before + 1));
});
