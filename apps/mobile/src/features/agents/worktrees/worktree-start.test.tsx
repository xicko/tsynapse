import type { AgentBranch, StartAgentsInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { savedStarts } from '../start/last-start-store';
import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const folder = '/home/me/projects';
const apart = /^In a worktree of its own/;

const branch = (name: string, current = false): AgentBranch => ({
  name,
  current,
  changedAt: '2026-01-02T03:04:05Z',
});

const started = () =>
  hub.requests
    .filter(({ method, path }) => method === 'POST' && path === '/agent-sessions')
    .map(({ body }) => (body as StartAgentsInputBody).targets);

async function openStart(url = '/agents/start') {
  hub.answer('post', '/agent-sessions', () => ({ items: [agents.session()] }));
  await agents.open(url);
  fireEvent.changeText(await screen.findByLabelText('What should it do?'), 'Fix it');
}

const pickComputer = () => fireEvent.press(screen.getByRole('checkbox', { name: /^desk/ }));

test('a session begins in a worktree from the branch that is picked', async () => {
  hub.answer('get', '/agent-branches', ({ query }) => ({
    items: query['directory'] === folder ? [branch('feat/cart'), branch('main', true)] : [],
  }));
  await openStart();
  pickComputer();
  const choice = await screen.findByRole('checkbox', { name: apart });
  expect(choice).not.toBeChecked();
  fireEvent.press(choice);
  expect(screen.getByRole('radio', { name: 'main' })).toBeChecked();
  fireEvent.press(screen.getByRole('radio', { name: 'feat/cart' }));
  fireEvent.press(screen.getByRole('button', { name: 'Start' }));
  await waitFor(() => expect(started()).toHaveLength(1));
  expect(started()[0]).toEqual([
    { nodeId: 'desk', provider: 'claude', directory: folder, worktreeFrom: 'feat/cart' },
  ]);
  const [remembered] = Object.values(savedStarts());
  expect(remembered?.choices['desk']?.branches).toEqual({ [folder]: 'feat/cart' });
});

test('without the choice the agent works in the folder', async () => {
  hub.answer('get', '/agent-branches', { items: [branch('main', true)] });
  await openStart();
  pickComputer();
  const choice = await screen.findByRole('checkbox', { name: apart });
  fireEvent.press(choice);
  fireEvent.press(screen.getByRole('checkbox', { name: apart }));
  fireEvent.press(screen.getByRole('button', { name: 'Start' }));
  await waitFor(() => expect(started()).toHaveLength(1));
  expect(started()[0]).toEqual([{ nodeId: 'desk', provider: 'claude', directory: folder }]);
});

test('a folder without Git says so', async () => {
  await openStart();
  pickComputer();
  expect(
    await screen.findByText('No worktree of its own here: the folder has no Git repository.'),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('checkbox', { name: apart })).toBeNull();
});

test.each([
  ['hub', 404, {}],
  ['computer', 409, { type: 'urn:tsynapse:agents:older-node' }],
])('an older %s offers no worktree', async (_, status, details) => {
  hub.fail('get', '/agent-branches', status, details);
  await openStart();
  pickComputer();
  await waitFor(() =>
    expect(hub.requests.some(({ path }) => path === '/agent-branches')).toBe(true),
  );
  await agents.wait(100);
  expect(screen.queryByRole('checkbox', { name: apart })).toBeNull();
  expect(screen.queryByText(/^No worktree/)).toBeNull();
});

test('says that the branches did not load, and offers a worktree after another try', async () => {
  hub.fail('get', '/agent-branches', 500);
  await openStart();
  pickComputer();
  expect(await screen.findByText('Did not load: branches')).toBeOnTheScreen();
  hub.answer('get', '/agent-branches', { items: [branch('main', true)] });
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  expect(await screen.findByRole('checkbox', { name: apart })).toBeOnTheScreen();
  expect(screen.queryByText(/^Did not load/)).toBeNull();
});

test('starting again keeps the branch, and says when it is gone', async () => {
  hub.answer('get', '/agent-branches', { items: [branch('main', true)] });
  const session = agents.session({ directory: folder, worktree: { from: 'feat/old' } });
  await openStart(`/agents/start?from=${session.id}`);
  expect(
    await screen.findByText('The branch feat/old is not there any more. Pick another one.'),
  ).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('radio', { name: 'main' }));
  fireEvent.press(screen.getByRole('button', { name: 'Start' }));
  await waitFor(() => expect(started()).toHaveLength(1));
  expect(started()[0]?.[0]?.worktreeFrom).toBe('main');
});
