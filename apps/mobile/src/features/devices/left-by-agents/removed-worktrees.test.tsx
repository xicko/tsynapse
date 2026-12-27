import type { AgentLeftoverList, RemovedWorktree, Settings } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '@/features/agents/testing/fake-agents';
import { createDevice } from '@/testing/device-fixture';
import { problem } from '@/testing/fake-hub';

const agents = installFakeAgents();
const { hub, known } = agents;
const page = '/devices/left/desk';
const folder = '/projects/.worktrees/cart';
const gone: RemovedWorktree = {
  folder,
  repository: '/projects/shop',
  branch: 'cart',
  removedAt: new Date(Date.now() - 2 * 86_400_000).toISOString(),
  sizeBytes: 4_100_000_000,
};
const settings: Settings = {
  alertsEnabled: true,
  wakeEnabled: true,
  removeDoneWorktrees: true,
  updatedAt: '2026-01-02T03:04:05Z',
};
const rowName = 'cart, 4.1 GB, Removed 2 days ago';
let list: AgentLeftoverList;

beforeEach(() => {
  const desk = createDevice({ id: 'desk', displayName: 'Desk', os: 'linux' });
  hub.answer('get', '/devices', { items: [desk] });
  hub.answer('get', '/devices/{deviceId}', desk);
  hub.answer('get', '/settings', settings);
  known.nodes = [computer('desk', { displayName: 'Desk', capabilities: ['agent'] })];
  list = { items: [], complete: true, weighing: false, removed: [gone] };
  hub.answer('get', '/agent-leftovers', () => list);
});

async function askToBringBack() {
  await agents.open(page);
  fireEvent.press(await screen.findByRole('button', { name: rowName }));
  fireEvent.press(await screen.findByText('Bring back'));
}

test('a worktree that was removed can be brought back', async () => {
  hub.answer('post', '/agent-leftovers/bring-back', () => {
    list = { ...list, removed: [] };
    return undefined;
  });
  await askToBringBack();
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: rowName })).not.toBeOnTheScreen(),
  );
  expect(await screen.findByText('cart is back')).toBeOnTheScreen();
  expect(hub.requests.findLast(({ method }) => method === 'POST')?.body).toEqual({
    nodeId: 'desk',
    folder,
  });
});

test('a worktree that cannot come back says why and stays in the list', async () => {
  hub.respond('post', '/agent-leftovers/bring-back', () =>
    problem(409, { detail: 'its folder or its branch is in use again' }),
  );
  await askToBringBack();
  expect(await screen.findByText('Could not bring back cart')).toBeOnTheScreen();
  expect(screen.getByText('its folder or its branch is in use again')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: rowName })).toBeOnTheScreen();
});

test('the page says whether finished worktrees go by themselves', async () => {
  await agents.open(page);
  expect(
    await screen.findByText(/The finished worktree of an agent is deleted after a day/),
  ).toBeOnTheScreen();
});

test('without that setting nothing is deleted after a day', async () => {
  hub.answer('get', '/settings', { ...settings, removeDoneWorktrees: false });
  await agents.open(page);
  expect(await screen.findByText(/Nothing here is deleted by itself/)).toBeOnTheScreen();
  expect(screen.queryByText(/is deleted after a day/)).toBeNull();
});
