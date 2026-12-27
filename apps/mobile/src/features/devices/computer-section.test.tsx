import type { Node } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { renderWithHub } from '@/testing/render-with-hub';

import { ComputerSection } from './computer-section';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(() => Promise.resolve(true)),
}));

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

const show = () =>
  renderWithHub(hub, <ComputerSection device={{ id: 'node-1', os: 'linux' }} now={Date.now()} />);

test('a device without tsynapse has no such part', async () => {
  hub.answer('get', '/nodes', { items: [{ ...desktop, id: 'node-2' }] });
  show();
  await waitFor(() => expect(hub.countOf('get', '/nodes')).toBe(1));
  expect(screen.queryByText('tsynapse on this computer')).toBeNull();
});

test('a page says when this part did not load', async () => {
  const attic = createDevice({ id: 'attic', os: 'linux' });
  hub.answer('get', '/devices', { items: [attic] });
  hub.answer('get', '/devices/{deviceId}', attic);
  hub.fail('get', '/nodes', 500);
  await openApp(hub, '/devices/attic?tab=settings');
  expect(await screen.findByText(/^Did not load: .*tsynapse on this computer/)).toBeOnTheScreen();
});

test('says the version and whether it is connected', async () => {
  hub.answer('get', '/nodes', { items: [desktop] });
  show();
  expect(await screen.findByText('Connected')).toBeOnTheScreen();
  expect(screen.getByText('0.1.0')).toBeOnTheScreen();
});

test('refetches when a computer changes', async () => {
  hub.answer('get', '/nodes', { items: [desktop] });
  show();
  await screen.findByText('Connected');
  await hub.connect();
  hub.answer('get', '/nodes', { items: [{ ...desktop, connected: false }] });
  hub.publish({ type: 'node.updated', data: { nodeId: 'node-1' } });
  expect(await screen.findByText('Not connected')).toBeOnTheScreen();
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
    ],
  });
  show();
  expect(await screen.findByText('Not allowed to run coding agents yet')).toBeOnTheScreen();
  expect(
    screen.getByText(
      `Run ~/tsynapse/hub.sh trust agent:node-1 on the computer of the hub. The hub says: ${reason}.`,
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
  show();
  expect(await screen.findByText('Not available: agents')).toBeOnTheScreen();
  expect(screen.getByText('No coding agent is installed.')).toBeOnTheScreen();
  expect(screen.getByText('Not available: receiving files')).toBeOnTheScreen();
  expect(screen.getByText('The disk is away.')).toBeOnTheScreen();
});

test('says what keeps a computer from working well', async () => {
  hub.answer('get', '/nodes', { items: [{ ...desktop, problem: 'Two nodes run on it.' }] });
  show();
  expect(await screen.findByText('Two nodes run on it.')).toBeOnTheScreen();
});

test('a computer that was not seen for a week can be removed, and a refusal is shown', async () => {
  const eightDaysAgo = new Date(Date.now() - 8 * 24 * 60 * 60_000).toISOString();
  hub.answer('get', '/nodes', {
    items: [{ ...desktop, connected: false, disconnectedAt: eightDaysAgo }],
  });
  hub.fail('delete', '/nodes/{nodeId}', 409, { detail: 'this computer is connected' });
  show();
  fireEvent.press(await screen.findByRole('button', { name: 'Remove desk' }));
  expect(await screen.findByText('Not removed')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Remove desk' })).toBeOnTheScreen();
});
