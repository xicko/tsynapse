import type { Node } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { NodesScreen } from './nodes-screen';

const hub = installFakeHub();

const desktop: Node = {
  id: 'node-1',
  name: 'desk.example.ts.net',
  displayName: 'desk',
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
  expect(screen.getByText('battery level, waking devices')).toBeOnTheScreen();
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

test('says what the hub does not trust a computer with and how to change it', async () => {
  const reason = 'TSYN_TRUSTED_NODES has neither agent:node-1 nor agent:desk';
  hub.answer('get', '/nodes', {
    items: [
      {
        ...desktop,
        withheldCapabilities: [
          { capability: 'agent', reason },
          { capability: 'terminal', reason: 'no list of trusted computers' },
        ],
      },
      { ...desktop, id: 'node-2', name: 'laptop' },
    ],
  });
  renderWithHub(hub, <NodesScreen />);
  expect(await screen.findByText('Not allowed to run coding agents yet')).toBeOnTheScreen();
  expect(
    screen.getByText(
      `Add agent:node-1 to TSYN_TRUSTED_NODES on the hub and start the hub again. The hub says: ${reason}.`,
    ),
  ).toBeOnTheScreen();
  expect(screen.getByText('Not allowed to open a terminal yet')).toBeOnTheScreen();
  expect(screen.getAllByText(/^Not allowed to/)).toHaveLength(2);
});

test('says why a computer cannot do something that its owner allowed', async () => {
  hub.answer('get', '/nodes', {
    items: [
      {
        ...desktop,
        unavailableCapabilities: [
          { capability: 'agent', reason: 'no coding agent is installed' },
          { capability: 'files', reason: 'The disk is away.' },
        ],
      },
    ],
  });
  renderWithHub(hub, <NodesScreen />);
  expect(await screen.findByText('Not available: agents')).toBeOnTheScreen();
  expect(screen.getByText('No coding agent is installed.')).toBeOnTheScreen();
  expect(screen.getByText('Not available: receiving files')).toBeOnTheScreen();
  expect(screen.getByText('The disk is away.')).toBeOnTheScreen();
});

test('says what keeps a computer from working well', async () => {
  hub.answer('get', '/nodes', { items: [{ ...desktop, problem: 'Two nodes run on it.' }] });
  renderWithHub(hub, <NodesScreen />);
  expect(await screen.findByText('Two nodes run on it.')).toBeOnTheScreen();
});
