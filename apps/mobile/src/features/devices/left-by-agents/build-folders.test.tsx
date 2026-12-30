import type { AgentLeftover, AgentLeftoverList } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '@/features/agents/testing/fake-agents';
import { createDevice } from '@/testing/device-fixture';
import { problem } from '@/testing/fake-hub';

const agents = installFakeAgents();
const { hub, known } = agents;
const folder = '/projects/.worktrees/cart';
const megabyte = 1_000_000;
const built: AgentLeftover = {
  folder,
  repository: '/projects/shop',
  branch: 'cart',
  changedAt: new Date(Date.now() - 3 * 86_400_000).toISOString(),
  sizeBytes: 7600 * megabyte,
  files: 0,
  commits: 0,
  ignored: [],
  ignoredCount: 0,
  builds: [
    { folder: 'desktop/target', sizeBytes: 6000 * megabyte },
    { folder: 'node_modules', sizeBytes: 1500 * megabyte },
  ],
};
const rowName = 'cart, 7.6 GB, All of it is merged · 7.5 GB in build folders · changed 3 days ago';
let list: AgentLeftoverList;

const deletions = () => hub.requests.filter(({ method }) => method !== 'GET');

beforeEach(() => {
  const desk = createDevice({ id: 'desk', displayName: 'Desk', os: 'linux' });
  hub.answer('get', '/devices', { items: [desk] });
  hub.answer('get', '/devices/{deviceId}', desk);
  known.nodes = [computer('desk', { displayName: 'Desk', capabilities: ['agent', 'terminal'] })];
  list = { items: [built], complete: true, weighing: false };
  hub.answer('get', '/agent-leftovers', () => list);
});

async function askToDelete() {
  await agents.open('/devices/left/desk');
  fireEvent.press(await screen.findByRole('button', { name: rowName }));
  fireEvent.press(await screen.findByText('Delete build folders'));
  expect(await screen.findByText('Delete the build folders of cart?')).toBeOnTheScreen();
}

test('build folders are deleted only after a question that names them and their size', async () => {
  hub.answer('post', '/agent-leftovers/clear-builds', () => {
    const { builds: _, ...cleared } = built;
    list = { ...list, items: [{ ...cleared, sizeBytes: 100 * megabyte }] };
    return { sizeBytes: 7500 * megabyte };
  });
  await askToDelete();
  expect(
    screen.getByText(/^7.5 GB comes free: desktop\/target and node_modules\./),
  ).toBeOnTheScreen();
  expect(deletions()).toEqual([]);
  fireEvent.press(screen.getByRole('button', { name: 'Delete' }));
  expect(await screen.findByText('7.5 GB is free again')).toBeOnTheScreen();
  expect(deletions().map(({ path, body }) => [path, body])).toEqual([
    [
      '/agent-leftovers/clear-builds',
      { nodeId: 'desk', folder, builds: ['desktop/target', 'node_modules'] },
    ],
  ]);
  fireEvent.press(await screen.findByRole('button', { name: /^cart, 100 MB/ }));
  expect(await screen.findByText('Copy the path')).toBeOnTheScreen();
  expect(screen.queryByText('Delete build folders')).not.toBeOnTheScreen();
});

test('a no deletes nothing', async () => {
  await askToDelete();
  fireEvent.press(screen.getByRole('button', { name: 'Cancel' }));
  await waitFor(() =>
    expect(screen.queryByText('Delete the build folders of cart?')).not.toBeOnTheScreen(),
  );
  expect(deletions()).toEqual([]);
});

test('build folders in use stay, and the page says who uses them', async () => {
  const detail = 'node is running there. Nothing was deleted';
  hub.respond('post', '/agent-leftovers/clear-builds', () => problem(409, { detail }));
  await askToDelete();
  fireEvent.press(screen.getByRole('button', { name: 'Delete' }));
  expect(await screen.findByText('Could not delete the build folders of cart')).toBeOnTheScreen();
  expect(screen.getByText(detail)).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: rowName })).toBeOnTheScreen();
});
