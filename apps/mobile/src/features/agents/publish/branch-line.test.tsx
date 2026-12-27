import type { AgentFolderChanges, AgentPullRequest, AgentSessionBranch } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Linking } from 'react-native';

import { computer, installFakeAgents, noChanges } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const branchPath = '/agent-sessions/{sessionId}/branch';
const changesPath = '/agent-sessions/{sessionId}/changes';
const changes: AgentFolderChanges = {
  ...noChanges,
  files: [{ kind: 'change', path: 'src/cart.ts', added: 2, removed: 1, version: '1' }],
};
const url = 'https://github.com/someone/shop/pull/12';
const pullRequest: AgentPullRequest = {
  number: 12,
  title: 'Fix the cart',
  url,
  state: 'open',
  draft: false,
  conflicts: false,
  base: 'main',
  checks: { passed: 4, failed: 0, running: 2 },
};
const open: AgentSessionBranch = {
  name: 'fix',
  main: 'main',
  uncommitted: 0,
  unpushed: 0,
  pullRequest,
};

const button = (name: string | RegExp) => screen.findByRole('button', { name });
const looked = () => hub.countOf('get', branchPath);

async function openChanges(branch?: AgentSessionBranch, shown = changes, inProject = false) {
  hub.answer('get', changesPath, shown);
  if (branch) hub.answer('get', branchPath, branch);
  const session = agents.session({ state: 'idle' });
  const project = inProject ? agents.project(session) : undefined;
  const app = await agents.open(`/agents/changes/${session.id}`);
  return { session, project, app };
}

test('the pull request is shown while its checks run, and opens after a question', async () => {
  const openUrl = jest.spyOn(Linking, 'openURL').mockResolvedValue(undefined);
  await openChanges(open);
  fireEvent.press(await button('#12 Fix the cart, Open, 2 of 6 checks still run'));
  fireEvent.press(await button('Open'));
  await waitFor(() => expect(openUrl).toHaveBeenCalledWith(url));
  hub.answer('get', branchPath, {
    ...open,
    pullRequest: { ...pullRequest, checks: { passed: 5, failed: 1, running: 0 } },
  });
  await agents.wait(30_000);
  expect(await button('#12 Fix the cart, 1 of 6 checks failed, Open')).toBeOnTheScreen();
});

test('in a project it leads to the page of the pull request', async () => {
  const { project, app } = await openChanges(open, changes, true);
  fireEvent.press(await button(/^#12 Fix the cart/));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/pulls/${project?.id}/12`));
});

test('with an open pull request the agent only pushes to it', async () => {
  await openChanges(open);
  fireEvent.press(await button('Commit and push…'));
  expect(await screen.findByRole('radio', { name: /^Commit and push/ })).toBeChecked();
  expect(screen.queryByRole('radio', { name: /pull request$/ })).toBeNull();
});

test('a repository without a remote offers only a commit', async () => {
  await openChanges({ name: 'main', unpushed: 0, uncommitted: 1, pullRequestUnknown: 'no_remote' });
  fireEvent.press(await button('Commit…'));
  expect(await screen.findAllByRole('radio')).toHaveLength(1);
});

test('without a login it says what to do, and looks again by itself', async () => {
  agents.known.nodes = [computer('desk', { capabilities: ['agent', 'terminal'] })];
  await openChanges({ name: 'fix', unpushed: 1, uncommitted: 0, pullRequestUnknown: 'signed_out' });
  expect(await screen.findByText(/run this once in a terminal on desk/)).toBeOnTheScreen();
  expect(screen.getByText('gh auth login')).toBeOnTheScreen();
  expect(await button('Open a terminal')).toBeOnTheScreen();
  hub.answer('get', branchPath, open);
  await agents.wait(60_000);
  expect(await button(/^#12 Fix the cart/)).toBeOnTheScreen();
});

test('the branch is shown when nothing is different', async () => {
  await openChanges(open, noChanges);
  expect(await screen.findByText('Nothing is different')).toBeOnTheScreen();
  expect(await button(/^#12 Fix the cart/)).toBeOnTheScreen();
});

test.each([
  ['an old computer', 409, 'urn:tsynapse:agents:older-node'],
  ['an old hub', 404, 'about:blank'],
])('%s shows no line, no problem, and is not asked again', async (_, status, type) => {
  hub.fail('get', branchPath, status, { type });
  await openChanges();
  expect(await button('Open a pull request…')).toBeOnTheScreen();
  await waitFor(() => expect(looked()).toBe(1));
  await agents.wait(120_000);
  expect(looked()).toBe(1);
  expect(screen.queryByRole('alert')).toBeNull();
});
