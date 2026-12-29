import type { AgentPullRequestDone, AgentWholePullRequest } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '../testing/fake-agents';
import { answered, wholePull } from '../testing/fake-pull';

const agents = installFakeAgents();
const { hub } = agents;
const onePath = '/agent-projects/{projectId}/pull-requests/{number}';
const mergePath = '/agent-projects/{projectId}/pull-requests/{number}/merge';
const commentPath = '/agent-projects/{projectId}/pull-requests/{number}/comments';
const allowPath = '/agent-github-changes/{nodeId}';

const button = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => {
  const found = await button(name);
  await waitFor(() => expect(found).toBeEnabled());
  fireEvent.press(found);
};
const sent = (method: string, end: string) =>
  hub.requests
    .filter((request) => request.method === method && request.path.includes(end))
    .map(({ body }) => body);

type Beginning = {
  readonly pull?: Partial<AgentWholePullRequest>;
  readonly mayChange?: boolean;
  readonly done?: AgentPullRequestDone;
};

async function openPull({ pull = {}, mayChange = true, done = {} }: Beginning = {}) {
  agents.known.nodes = [computer('desk', { capabilities: ['agent', 'terminal'] })];
  const shown = { allowed: mayChange };
  hub.answer('get', onePath, () => answered(wholePull(pull), { mayChange: shown.allowed }));
  hub.answer('put', allowPath, ({ body }) => {
    shown.allowed = (body as { allowed: boolean }).allowed;
    return undefined;
  });
  hub.answer('post', mergePath, done);
  hub.answer('post', commentPath, undefined);
  const project = agents.project(agents.session({ title: 'Release', state: 'idle' }), [], {
    repository: 'github.com/someone/shop',
  });
  return agents.open(`/agents/pulls/${project.id}/12`);
}

const merged = { nodeId: 'desk', directory: '/home/me/projects', head: 'abc', method: 'squash' };
const squash = {
  commitsInAll: 3,
  merge: { method: 'squash' },
  checks: { passed: 2, failed: 0, running: 1 },
} as const;

test('the first merge asks for the computer once, and then for this merge', async () => {
  await openPull({ pull: squash, mayChange: false });
  await press('Merge…');
  expect(await screen.findByText('Comment and merge through desk?')).toBeOnTheScreen();
  await press('Allow');
  expect(await screen.findByText('Merge #12 into main?')).toBeOnTheScreen();
  expect(
    screen.getByText(/^3 commits of change-12 become one commit on main\.\s+1 of 3 checks still/),
  ).toBeOnTheScreen();
  expect(sent('POST', '/merge')).toEqual([]);
  await press('Merge');
  await waitFor(() => expect(sent('POST', '/merge')).toEqual([merged]));
  expect(sent('PUT', '/agent-github-changes/desk')).toEqual([{ allowed: true }]);
  expect(await screen.findByText('#12 is merged into main')).toBeOnTheScreen();
});

test('a no to either question sends nothing', async () => {
  await openPull({ pull: squash, mayChange: false });
  await press('Merge…');
  await press('Cancel');
  await agents.wait(1_000);
  expect(sent('PUT', '')).toEqual([]);
  await press('Merge…');
  await press('Allow');
  expect(await screen.findByText('Merge #12 into main?')).toBeOnTheScreen();
  await press('Cancel');
  await agents.wait(1_000);
  expect(sent('POST', '/merge')).toEqual([]);
});

test('a device that may not allow it hears why, and is not asked to merge', async () => {
  await openPull({ pull: squash, mayChange: false });
  hub.fail('put', allowPath, 403, { detail: 'only a phone or tablet can allow this' });
  await press('Merge…');
  await press('Allow');
  expect(await screen.findByText('It was not allowed')).toBeOnTheScreen();
  expect(screen.queryByText('Merge #12 into main?')).toBeNull();
});

test('a device that is known not to allow it reads so before a press', async () => {
  hub.answer('get', '/approvers', {
    mayApprove: true,
    because: 'no-phone',
    trustRefusal: 'only a phone or tablet can allow this. TSYN_TRUST_FROM on the hub changes that',
    items: [],
  });
  await openPull({ pull: squash, mayChange: false });
  expect(await screen.findAllByText(/^Only a phone or tablet can allow this/)).toHaveLength(2);
  expect(await button('Merge…')).toBeDisabled();
  expect(screen.queryByRole('button', { name: 'Write a comment…' })).toBeNull();
});

test('a push in between is told, and the page is read again', async () => {
  await openPull({ pull: squash, done: { hindrance: 'moved' } });
  await press('Merge…');
  const before = hub.countOf('get', onePath);
  await press('Merge');
  expect(await screen.findByText('It was not merged')).toBeOnTheScreen();
  expect(screen.getByText(/^Something was pushed after this page was loaded/)).toBeOnTheScreen();
  await waitFor(() => expect(hub.countOf('get', onePath)).toBeGreaterThan(before));
});

test('the command of the project is typed into a terminal, and GitHub is left alone', async () => {
  hub.fail('post', '/terminals', 503);
  await openPull({
    mayChange: false,
    pull: {
      merge: {
        method: 'merge',
        hindrance: 'blocked',
        command: { line: 'pnpm run merge 12', script: 'node merge.mjs', directory: '/shop' },
      },
    },
  });
  await press('Merge…');
  expect(await screen.findByText(/pnpm run merge 12\s+It runs: node merge\.mjs/)).toBeOnTheScreen();
  await press('Open the terminal');
  await waitFor(() =>
    expect(sent('POST', '/terminals')).toEqual([
      expect.objectContaining({ nodeId: 'desk', directory: '/shop', typed: 'pnpm run merge 12' }),
    ]),
  );
  expect(sent('POST', '/merge')).toEqual([]);
});

test.each([
  ['blocked', /^A rule of the repository blocks the merge/],
  ['queue', /merges through a queue/],
  ['draft', 'A draft cannot be merged yet.'],
] as const)('a merge that is held back says why: %s', async (hindrance, reason) => {
  await openPull({ pull: { merge: { method: 'merge', hindrance } } });
  expect(await button('Merge…')).toBeDisabled();
  expect(screen.getByText(reason)).toBeOnTheScreen();
});

test('without the right to merge, and after the merge, there is no button', async () => {
  await openPull({ pull: { merge: { method: 'merge', hindrance: 'no_right' } } });
  expect(await button('Open on GitHub')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Merge…' })).toBeNull();
});

test('a comment that GitHub refuses keeps its words, and one that arrives closes the sheet', async () => {
  await openPull({ pull: { public: true } });
  hub.fail('post', commentPath, 409, { detail: 'GitHub refused the comment. It is locked' });
  await press('Write a comment…');
  fireEvent.changeText(await screen.findByLabelText('Comment'), 'Thanks');
  expect(screen.getByText(/Everybody can read it there\.$/)).toBeOnTheScreen();
  await press('Send');
  expect(await screen.findByText('GitHub refused the comment. It is locked')).toBeOnTheScreen();
  expect(screen.getByLabelText('Comment')).toHaveProp('value', 'Thanks');
  hub.answer('post', commentPath, undefined);
  await press('Send');
  expect(await screen.findByText('The comment is on #12')).toBeOnTheScreen();
  expect(sent('POST', '/comments').at(-1)).toEqual({
    nodeId: 'desk',
    directory: '/home/me/projects',
    text: 'Thanks',
  });
});

test('the permission of a computer can be taken back below the comments', async () => {
  await openPull();
  const allowed = await screen.findByRole('switch', { name: 'Comment and merge' });
  expect(allowed).toBeChecked();
  act(() => fireEvent.press(allowed));
  await waitFor(() => expect(sent('PUT', '/desk')).toEqual([{ allowed: false }]));
});
