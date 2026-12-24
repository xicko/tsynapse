import type { AgentSession, AgentWorktreeRemoval } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { confirm } from '@tsynapse/ui';

import { installFakeAgents } from '../testing/fake-agents';

import { whatIsLost } from './use-worktree-removal';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const sure = jest.mocked(confirm);
const agents = installFakeAgents();
const { hub } = agents;

const worktree = {
  from: 'main',
  directory: '/home/me/projects/.worktrees/fix-1234',
  branch: 'agent-fix-1234',
};

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const forced = () =>
  hub.requests
    .filter(({ path }) => path.endsWith('/remove-worktree'))
    .map(({ body }) => (body as { force: boolean }).force);

async function openDetails(fields: Partial<AgentSession>) {
  const session = agents.session({ worktree, ...fields });
  await agents.open(`/agents/${session.id}`);
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
  return session;
}

function answerRemoval(session: AgentSession, left: Partial<AgentWorktreeRemoval>) {
  hub.answer('post', '/agent-sessions/{sessionId}/remove-worktree', ({ body }) => {
    const removed = (body as { force: boolean }).force || Object.keys(left).length === 0;
    if (removed) agents.change(session, { worktree: { ...worktree, removed: true } });
    return { files: 0, commits: 0, ...left, removed };
  });
}

beforeEach(() => sure.mockReset());

test('the details name the worktree and its branch', async () => {
  await openDetails({ state: 'idle' });
  expect(screen.getByText(worktree.directory)).toBeOnTheScreen();
  expect(screen.getByText('agent-fix-1234 from main')).toBeOnTheScreen();
});

test('a worktree with changes is removed only after a second yes', async () => {
  const session = await openDetails({ state: 'idle' });
  answerRemoval(session, { files: 2 });
  sure.mockResolvedValueOnce(true).mockResolvedValueOnce(false);
  fireEvent.press(button('Remove the worktree'));
  await waitFor(() => expect(sure).toHaveBeenCalledTimes(2));
  expect(sure).toHaveBeenLastCalledWith(
    expect.objectContaining({
      message: 'It holds 2 files with changes that are not committed. Nobody can bring them back.',
    }),
  );
  expect(forced()).toEqual([false]);

  sure.mockResolvedValue(true);
  await waitFor(() => expect(button('Remove the worktree')).toBeEnabled());
  fireEvent.press(button('Remove the worktree'));
  expect(await screen.findByText('The worktree was removed')).toBeOnTheScreen();
  expect(forced()).toEqual([false, false, true]);
  expect(screen.queryByLabelText('Message to the agent')).toBeNull();
  expect(screen.queryByRole('button', { name: 'Remove the worktree' })).toBeNull();
});

test('a clean worktree is removed after one question', async () => {
  const session = await openDetails({ state: 'stopped' });
  answerRemoval(session, {});
  sure.mockResolvedValue(true);
  fireEvent.press(button('Remove the worktree'));
  expect(await screen.findByText('The worktree was removed')).toBeOnTheScreen();
  expect(sure).toHaveBeenCalledTimes(1);
  expect(forced()).toEqual([false]);
});

test('an agent that works keeps its worktree', async () => {
  await openDetails({ state: 'working' });
  expect(button('Remove the worktree')).toBeDisabled();
  expect(screen.getByText('Stop the agent first to remove its worktree.')).toBeOnTheScreen();
});

test('what would be lost is counted in words', () => {
  expect(whatIsLost({ removed: false, files: 1, commits: 1_200 })).toBe(
    'It holds 1 file with changes that are not committed and 1,200 commits that are on no branch. Nobody can bring them back.',
  );
});
