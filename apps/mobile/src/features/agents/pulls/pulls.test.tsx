import type { AgentOpenPullRequest, AgentProject, AgentPullRequestList } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const listPath = '/agent-projects/{projectId}/pull-requests';

const button = (name: string | RegExp) => screen.findByRole('button', { name });
const looked = () => hub.countOf('get', listPath);

function pull(number: number, fields: Partial<AgentOpenPullRequest> = {}): AgentOpenPullRequest {
  return {
    number,
    title: `Change ${number}`,
    url: `https://github.com/someone/shop/pull/${number}`,
    state: 'open',
    draft: false,
    conflicts: false,
    base: 'main',
    branch: `change-${number}`,
    author: 'someone',
    changedAt: new Date().toISOString(),
    added: 20,
    removed: 4,
    checks: { passed: 3, failed: 0, running: 0 },
    ...fields,
  };
}

const listOf = (items: readonly AgentOpenPullRequest[], more = {}): AgentPullRequestList => ({
  nodeId: 'desk',
  total: items.length,
  items,
  ...more,
});

function shop(fields: Partial<AgentProject> = {}): AgentProject {
  agents.known.nodes = [computer('desk', { capabilities: ['agent', 'terminal'] })];
  const manager = agents.session({ title: 'Release', state: 'idle' });
  return agents.project(manager, [], { repository: 'github.com/someone/shop', ...fields });
}

test('a project leads to its open pull requests, and what is wrong stands first', async () => {
  const failing = pull(12, {
    checks: { passed: 3, failed: 1, running: 0 },
    conflicts: true,
    review: 'approved',
  });
  hub.answer('get', listPath, listOf([failing, pull(9, { draft: true })]));
  const project = shop();
  const app = await agents.open(`/agents/projects/${project.id}`);
  fireEvent.press(await button('Pull requests, 2 open, 1 with a problem'));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/pulls/${project.id}`));
  expect(
    await button(/^#12 Change 12, 1 of 4 checks failed, conflicts with main, Approved someone · /),
  ).toBeOnTheScreen();
  expect(await button(/^#9 Change 9, Draft, 3 checks passed someone · /)).toBeOnTheScreen();
  expect(screen.getByText('2 open, 1 with a problem. Asked through desk.')).toBeOnTheScreen();
  expect(looked()).toBe(1);
});

test('GitHub is asked again only while checks run', async () => {
  hub.answer('get', listPath, listOf([pull(12, { checks: { passed: 1, failed: 0, running: 2 } })]));
  await agents.open(`/agents/pulls/${shop().id}`);
  expect(await button(/^#12 Change 12, 2 of 3 checks still run/)).toBeOnTheScreen();
  hub.answer('get', listPath, listOf([pull(12)]));
  await agents.wait(30_000);
  expect(await button(/^#12 Change 12, 3 checks passed/)).toBeOnTheScreen();
  const before = looked();
  await agents.wait(120_000);
  expect(looked()).toBe(before);
});

test('a computer without a login says what to run there, and looks again', async () => {
  hub.answer('get', listPath, { obstacle: 'signed_out', nodeId: 'desk', total: 0, items: [] });
  await agents.open(`/agents/pulls/${shop().id}`);
  expect(await screen.findByText('Sign in to GitHub on desk once')).toBeOnTheScreen();
  expect(screen.getByText('gh auth login')).toBeOnTheScreen();
  expect(await button('Open a terminal')).toBeOnTheScreen();
  hub.answer('get', listPath, listOf([pull(12)]));
  fireEvent.press(await button('Look again'));
  expect(await button(/^#12 Change 12/)).toBeOnTheScreen();
});

test('a next page that fails leaves what is there', async () => {
  hub.answer('get', listPath, ({ query }) =>
    query['cursor']
      ? { obstacle: 'unreachable', nodeId: 'desk', total: 0, items: [] }
      : listOf([pull(12)], { total: 31, nextCursor: 'more' }),
  );
  await agents.open(`/agents/pulls/${shop().id}`);
  expect(await button(/^#12 Change 12/)).toBeOnTheScreen();
  fireEvent(screen.getByTestId('query-list'), 'endReached');
  expect(await button('Load more')).toBeOnTheScreen();
  expect(await button(/^#12 Change 12/)).toBeOnTheScreen();
});

test.each([
  ['a repository on another host', { repository: 'git.example.com/someone/shop' }],
  ['a folder', { kind: 'folder' as const, repository: '' }],
])('%s has no row for pull requests, and nobody is asked', async (_, fields) => {
  const project = shop(fields);
  await agents.open(`/agents/projects/${project.id}`);
  expect(await screen.findByText('Computers')).toBeOnTheScreen();
  expect(screen.queryByText('Pull requests')).toBeNull();
  expect(looked()).toBe(0);
});
