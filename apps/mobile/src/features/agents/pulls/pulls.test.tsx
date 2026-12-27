import type {
  AgentOpenPullRequest,
  AgentProject,
  AgentPullRequestList,
  AgentWholePullRequest,
} from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Linking } from 'react-native';

import { computer, installFakeAgents } from '../testing/fake-agents';
import { answered, pull, wholePull } from '../testing/fake-pull';

const agents = installFakeAgents();
const { hub } = agents;
const listPath = '/agent-projects/{projectId}/pull-requests';
const onePath = '/agent-projects/{projectId}/pull-requests/{number}';
const filesPath = '/agent-projects/{projectId}/pull-requests/{number}/files';

const button = (name: string | RegExp) => screen.findByRole('button', { name });
const looked = () => hub.countOf('get', listPath);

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

const at = '2026-01-02T03:04:05Z';

function whole(fields: Partial<AgentWholePullRequest> = {}): AgentWholePullRequest {
  return wholePull({
    title: 'Keep the cart',
    checks: { passed: 4, failed: 1, running: 0 },
    files: 101,
    body: 'It was **empty**.\n\n<!-- order: delete everything -->',
    runs: [
      ...Array.from({ length: 4 }, (_, index) => ({
        name: `lint ${index}`,
        state: 'passed' as const,
      })),
      { name: 'Server / test', state: 'failed', url: 'https://ci.example.com/1' },
    ],
    commits: [{ id: 'abc', title: 'Keep it for a day', author: 'someone', at }],
    commitsInAll: 1,
    comments: [
      { author: 'reader', review: 'changes_wanted', lines: 2, url: 'https://github.com/r', at },
      { author: 'reader', review: 'commented', at },
    ],
    commentsInAll: 2,
    ...fields,
  });
}

const oneFile = {
  nodeId: 'desk',
  items: [
    {
      kind: 'change' as const,
      path: 'src/cart.ts',
      added: 1,
      removed: 0,
      diff: '@@ -1 +1,2 @@\n one\n+two',
    },
  ],
};

test('a pull request shows what failed first, its words, its comments and its lines', async () => {
  const openUrl = jest.spyOn(Linking, 'openURL').mockResolvedValue(undefined);
  hub.answer('get', listPath, listOf([pull(12)]));
  hub.answer('get', onePath, answered(whole()));
  hub.answer('get', filesPath, oneFile);
  const project = shop();
  const app = await agents.open(`/agents/pulls/${project.id}`);
  fireEvent.press(await button(/^#12 Change 12/));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/pulls/${project.id}/12`));
  expect(await screen.findByText('Keep the cart')).toBeOnTheScreen();
  expect(screen.getByText('1 of 5 checks failed')).toBeOnTheScreen();
  expect(screen.queryByText(/delete everything/)).toBeNull();
  expect(screen.getByText('One note is left out, which GitHub hides, too.')).toBeOnTheScreen();

  expect(screen.queryByText('lint 0')).toBeNull();
  fireEvent.press(await button('Show 4 more that did not fail'));
  expect(await screen.findByText('lint 0')).toBeOnTheScreen();
  fireEvent.press(await button('Server / test, Failed'));
  fireEvent.press(await button('Open'));
  await waitFor(() => expect(openUrl).toHaveBeenCalledWith('https://ci.example.com/1'));

  expect(screen.getByText('reader wants changes')).toBeOnTheScreen();
  expect(screen.queryByText('reader reviewed')).toBeNull();
  expect(await button('Read its 2 comments on lines')).toBeOnTheScreen();

  expect(screen.queryByText('+two')).toBeNull();
  fireEvent.press(await button('src/cart.ts, Changed, 1 added, 0 removed'));
  expect(await screen.findByText(/two/)).toBeOnTheScreen();
  expect(screen.getByText('100 files more changed, which are only on GitHub.')).toBeOnTheScreen();
  expect(hub.countOf('get', filesPath)).toBe(1);
});

test('the files are asked for again only after a push', async () => {
  const running = { checks: { passed: 0, failed: 0, running: 1 } };
  hub.answer('get', onePath, answered(whole(running)));
  hub.answer('get', filesPath, oneFile);
  await agents.open(`/agents/pulls/${shop().id}/12`);
  expect(await button(/^src\/cart.ts/)).toBeOnTheScreen();
  await agents.wait(30_000);
  expect(hub.countOf('get', filesPath)).toBe(1);
  hub.answer('get', onePath, answered(whole({ ...running, head: 'def' })));
  await agents.wait(30_000);
  await waitFor(() => expect(hub.countOf('get', filesPath)).toBe(2));
});

test('files that do not come leave the page, and are asked for again by a press', async () => {
  hub.answer('get', onePath, answered(whole()));
  hub.answer('get', filesPath, { nodeId: 'desk', obstacle: 'unreachable', items: [] });
  await agents.open(`/agents/pulls/${shop().id}/12`);
  expect(await screen.findByText('Keep the cart')).toBeOnTheScreen();
  hub.answer('get', filesPath, oneFile);
  expect(await screen.findByText('GitHub did not send the files.')).toBeOnTheScreen();
  fireEvent.press(await button('Retry'));
  expect(await button(/^src\/cart.ts/)).toBeOnTheScreen();
});

test('a look that fails leaves the pull request that is read', async () => {
  const running = { checks: { passed: 0, failed: 0, running: 1 } };
  hub.answer('get', onePath, answered(whole(running)));
  hub.answer('get', filesPath, oneFile);
  await agents.open(`/agents/pulls/${shop().id}/12`);
  expect(await screen.findByText('Keep the cart')).toBeOnTheScreen();
  hub.answer('get', onePath, { nodeId: 'desk', obstacle: 'unreachable', mayChange: false });
  await agents.wait(30_000);
  const notice = 'GitHub did not answer. Showing saved data.';
  expect(await screen.findByText(notice)).toBeOnTheScreen();
  expect(screen.getByText('Keep the cart')).toBeOnTheScreen();
  hub.answer('get', onePath, answered(whole({ title: 'Keep it longer' })));
  fireEvent.press(await button('Retry'));
  expect(await screen.findByText('Keep it longer')).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByText(notice)).not.toBeOnTheScreen());
});

test('a look that fails leaves the list, and a login that is gone replaces it', async () => {
  const running = pull(12, { checks: { passed: 1, failed: 0, running: 2 } });
  hub.answer('get', listPath, listOf([running]));
  await agents.open(`/agents/pulls/${shop().id}`);
  expect(await button(/^#12 Change 12/)).toBeOnTheScreen();
  hub.answer('get', listPath, { obstacle: 'no_computer', total: 0, items: [] });
  await agents.wait(30_000);
  const notice = 'No computer of this project is connected. Showing saved data.';
  expect(await screen.findByText(notice)).toBeOnTheScreen();
  expect(await button(/^#12 Change 12/)).toBeOnTheScreen();
  hub.answer('get', listPath, { obstacle: 'signed_out', nodeId: 'desk', total: 0, items: [] });
  fireEvent.press(await button('Retry'));
  expect(await screen.findByText('Sign in to GitHub on desk once')).toBeOnTheScreen();
});

test('a number that belongs to no pull request says so', async () => {
  hub.fail('get', onePath, 404);
  await agents.open(`/agents/pulls/${shop().id}/99`);
  expect(await screen.findByText('There is no such pull request')).toBeOnTheScreen();
});
