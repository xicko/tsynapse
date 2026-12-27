import type { UnfinishedCode, UnfinishedCodeList, UnfinishedCodePush } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { focusManager, useQueryClient } from '@tanstack/react-query';
import { useState, type ReactNode } from 'react';
import { Text } from 'react-native';

import { problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { computer, installFakeAgents } from '../testing/fake-agents';

import { useUnpushed } from './unpushed-queries';
import { workText } from './unpushed-words';

const agents = installFakeAgents();
const { hub, known } = agents;

const daysAgo = (days: number) => new Date(Date.now() - days * 86_400_000).toISOString();

const work = (fields: Partial<UnfinishedCode> = {}): UnfinishedCode => ({
  repository: '/projects/shop',
  folder: '/projects/shop',
  branch: 'main',
  hasRemote: true,
  wasPushed: false,
  files: 0,
  commits: 0,
  changedAt: daysAgo(3),
  ...fields,
});

const found = (
  items: readonly UnfinishedCode[],
  fields: Partial<UnfinishedCodeList> = {},
): UnfinishedCodeList => ({ items, unread: [], moreBranches: 0, complete: true, ...fields });

const open = () => agents.open('/agents?tab=unpushed');
const on = (name: string) => within(screen.getByLabelText(name));
const answerOf = async (name: string) => within(await screen.findByLabelText(name));
const asked = () =>
  hub.requests
    .filter(({ path }) => path === '/unfinished-code')
    .map(({ query }) => query['nodeId']);

function answer(
  byComputer: Readonly<Record<string, () => UnfinishedCodeList | Promise<UnfinishedCodeList>>>,
) {
  hub.answer('get', '/unfinished-code', ({ query }) => {
    const respond = byComputer[query['nodeId'] ?? ''];
    if (!respond) throw new Error('A computer was asked that should not be');
    return respond();
  });
}

afterEach(() => act(() => focusManager.setFocused(undefined)));

beforeEach(() => {
  known.nodes = [
    computer('desk', { capabilities: ['terminal', 'agent'] }),
    computer('attic', { capabilities: ['agent'] }),
    computer('cellar', { capabilities: ['agent'], connected: false }),
    computer('printer', { capabilities: ['battery'] }),
  ];
});

test('each computer with agents is asked, and a slow one holds nobody up', async () => {
  const slow = createGate();
  answer({
    desk: () => found([work({ branch: 'fix/cart', files: 12, commits: 3 })]),
    attic: async () => {
      await slow.pass();
      return found([]);
    },
  });
  await open();
  expect(
    await screen.findByRole('button', {
      name: 'fix/cart, 12 files not committed, 3 commits not pushed · 3 days ago',
    }),
  ).toBeOnTheScreen();
  expect(on('desk').getByText('1 not pushed')).toBeOnTheScreen();
  expect(screen.getByText('Looking at attic…')).toBeOnTheScreen();
  slow.open();
  expect((await answerOf('attic')).getByText('Everything is pushed')).toBeOnTheScreen();
  expect(asked()).toEqual(['desk', 'attic']);
  expect(screen.getByText('cellar')).toBeOnTheScreen();
  expect(screen.getByText('Not connected.')).toBeOnTheScreen();
  expect(screen.queryByText('printer')).toBeNull();
});

test('work on no branch is told apart by its folder', async () => {
  const onNoBranch = (folder: string) => work({ folder, branch: undefined, files: 2 });
  answer({
    desk: () => found([onNoBranch('/projects/shop'), onNoBranch('/worktrees/trial')]),
    attic: () => found([]),
  });
  await open();
  expect(await screen.findByText('shop, on no branch')).toBeOnTheScreen();
  expect(screen.getByText('trial, on no branch')).toBeOnTheScreen();
});

test('what was not looked at never looks finished', async () => {
  known.nodes = ['desk', 'attic', 'office', 'studio'].map((name) =>
    computer(name, { capabilities: ['agent'] }),
  );
  const answers: Readonly<Record<string, () => Response>> = {
    desk: () => problem(409, { type: 'urn:tsynapse:agents:older-node', detail: 'Update it.' }),
    attic: () => problem(504, { detail: 'the node did not answer in time' }),
    office: () => Response.json(found([], { complete: false, obstacle: 'no_git' })),
    studio: () =>
      Response.json(found([], { complete: false, unread: ['/projects/archive'], moreBranches: 1 })),
  };
  hub.respond('get', '/unfinished-code', ({ query }) => {
    const respond = answers[query['nodeId'] ?? ''];
    if (!respond) throw new Error('A computer was asked that should not be');
    return respond();
  });
  await open();
  expect(
    await screen.findByText('Update tsynapse on this computer to see this.'),
  ).toBeOnTheScreen();
  expect(on('desk').getByText('Not looked at')).toBeOnTheScreen();
  expect(await screen.findByText('Git is not installed there.')).toBeOnTheScreen();
  expect(
    await screen.findByText('Could not read archive. 1 older branch is not shown.'),
  ).toBeOnTheScreen();
  expect(on('studio').getByText('Not all looked at')).toBeOnTheScreen();
  expect(screen.queryByText('Everything is pushed')).toBeNull();
  answer({ attic: () => found([]) });
  fireEvent.press(await screen.findByRole('button', { name: 'Ask attic again' }));
  expect(await on('attic').findByText('Everything is pushed')).toBeOnTheScreen();
});

function OnTheWeb({ children }: { readonly children: ReactNode }) {
  const client = useQueryClient();
  useState(() => client.setDefaultOptions({ queries: { refetchOnWindowFocus: true } }));
  return children;
}

function Shown() {
  const { data } = useUnpushed('desk');
  return <Text>{data ? 'Answered' : 'Looking'}</Text>;
}

test('coming back to the window does not look through a computer again', async () => {
  answer({ desk: () => found([]) });
  renderWithHub(
    hub,
    <OnTheWeb>
      <Shown />
    </OnTheWeb>,
  );
  expect(await screen.findByText('Answered')).toBeOnTheScreen();
  jest.setSystemTime(Date.now() + 60_000);
  await act(async () => {
    focusManager.setFocused(false);
    focusManager.setFocused(true);
    await Promise.resolve();
  });
  expect(asked()).toEqual(['desk']);
});

test('the first line to the hub does not look through a computer again', async () => {
  known.nodes = [computer('desk', { capabilities: ['agent'] })];
  answer({ desk: () => found([]) });
  await open();
  expect(await on('desk').findByText('Everything is pushed')).toBeOnTheScreen();
  const before = hub.countOf('get', '/nodes');
  await hub.connect();
  await waitFor(() => expect(hub.countOf('get', '/nodes')).toBeGreaterThan(before));
  expect(asked()).toEqual(['desk']);
});

test('an older hub says that it needs an update, and no button asks it again', async () => {
  known.nodes = [computer('desk', { capabilities: ['agent'] })];
  hub.respond('get', '/unfinished-code', () => problem(404, { detail: 'no route for GET' }));
  await open();
  expect(await on('desk').findByText('The hub needs an update for this.')).toBeOnTheScreen();
  expect(screen.queryByText(/no route/i)).toBeNull();
  expect(screen.queryByRole('button', { name: 'Ask desk again' })).toBeNull();
});

test('a row leads to an agent and to a terminal in its folder', async () => {
  known.nodes = known.nodes.slice(0, 1);
  const session = agents.session({ title: 'Fix the cart' });
  answer({
    desk: () =>
      found([
        work({ branch: 'fix/cart', folder: '/projects/.worktrees/cart', sessionId: session.id }),
        work({ branch: 'old', folder: undefined, files: undefined, commits: 1 }),
      ]),
  });
  hub.answer('post', '/terminals', { id: 'one', nodeId: 'desk', createdAt: daysAgo(0) });
  const app = await open();
  fireEvent.press(await screen.findByRole('button', { name: /^old, 1 commit not pushed, in no/ }));
  expect(await screen.findByText('Open a terminal in shop')).toBeOnTheScreen();
  expect(screen.queryByText('Open the last agent here')).toBeNull();
  fireEvent.press(screen.getByText('Open a terminal in shop'));
  await waitFor(() =>
    expect(hub.requests.findLast(({ method }) => method === 'POST')?.body).toMatchObject({
      nodeId: 'desk',
      directory: '/projects/shop',
    }),
  );
  await waitFor(() => expect(app.getPathname()).toBe('/terminal'));
});

const push = (fields: Partial<UnfinishedCodePush> = {}): UnfinishedCodePush => ({
  pushed: false,
  address: 'example.com/someone/shop',
  branch: 'unfinished/fix/cart-1a2b3c4d',
  commits: 1,
  files: ['cart.ts', 'total.ts'],
  fileCount: 2,
  omitted: [{ path: '.env', reason: 'secret' }],
  omittedCount: 1,
  seal: 'first',
  ...fields,
});

const pushes = () =>
  hub.requests.filter(({ path }) => path === '/unfinished-code/push').map(({ body }) => body);

const pressPush = async (row: RegExp) => {
  fireEvent.press(await screen.findByRole('button', { name: row }));
  fireEvent.press(await screen.findByText('Push to a new branch'));
};

test('work is pushed only after a yes to exactly what is there', async () => {
  known.nodes = known.nodes.slice(0, 1);
  const cart = work({ branch: 'fix/cart', files: 3, commits: 1, leftOut: 1 });
  let pushedAs: string | undefined;
  answer({ desk: () => found([{ ...cart, pushedAs }]) });
  const answers = [
    push(),
    push({ seal: 'second', fileCount: 1, files: ['cart.ts'], omitted: [], omittedCount: 0 }),
    push({ pushed: true }),
  ];
  hub.answer('post', '/unfinished-code/push', () => {
    const next = answers.shift();
    if (!next) throw new Error('One push too many was asked for');
    if (next.pushed) pushedAs = next.branch;
    return next;
  });
  await open();
  await pressPush(/^fix\/cart/);
  expect(await screen.findByText('Push this work?')).toBeOnTheScreen();
  expect(
    screen.getByText(
      [
        'This sends 2 files and 1 commit to example.com/someone/shop, as the new branch unfinished/fix/cart-1a2b3c4d.',
        'Files: cart.ts and total.ts.',
        'Not sent: .env (looks like a secret).',
        'The folder and its branch stay as they are.',
      ].join('\n\n'),
    ),
  ).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Push' }));
  expect(await screen.findByText('It changed. Push it as it is now?')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Push' }));
  expect(await screen.findByText('Pushed to a new branch')).toBeOnTheScreen();
  const place = { nodeId: 'desk', folder: '/projects/shop' };
  expect(pushes()).toEqual([place, { ...place, seen: 'first' }, { ...place, seen: 'second' }]);
  expect(
    await screen.findByRole('button', {
      name: 'fix/cart, Pushed as unfinished/fix/cart-1a2b3c4d, 1 file only here · 3 days ago',
    }),
  ).toBeOnTheScreen();
  expect(on('desk').getByText('Everything is pushed')).toBeOnTheScreen();
});

test('a push that cannot be done says why', async () => {
  known.nodes = known.nodes.slice(0, 1);
  answer({
    desk: () =>
      found([
        work({ branch: 'old', folder: undefined, files: undefined, commits: 1 }),
        work({ repository: '/projects/notes', branch: 'draft', hasRemote: false }),
      ]),
  });
  hub.respond('post', '/unfinished-code/push', () =>
    problem(409, { detail: 'Git on this computer is not signed in to example.com/someone/shop.' }),
  );
  await open();
  await pressPush(/^old/);
  expect(
    await screen.findByText('Git on this computer is not signed in to example.com/someone/shop.'),
  ).toBeOnTheScreen();
  expect(pushes()).toEqual([{ nodeId: 'desk', folder: '/projects/shop', branch: 'old' }]);
  fireEvent.press(screen.getByRole('button', { name: /^draft/ }));
  expect(await screen.findByText('The repository has no remote yet')).toBeOnTheScreen();
});

test('a long list begins with the newest', async () => {
  known.nodes = known.nodes.slice(0, 1);
  answer({
    desk: () =>
      found(Array.from({ length: 7 }, (_, index) => work({ branch: `b${index}`, commits: 1 }))),
  });
  await open();
  expect(await screen.findByText('b4')).toBeOnTheScreen();
  expect(screen.queryByText('b5')).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'Show 2 more, shop on desk' }));
  expect(await screen.findByText('b6')).toBeOnTheScreen();
});

describe('the words of a row', () => {
  test.each([
    [
      { hasRemote: false, files: 2, commits: undefined },
      'Only on this computer, 2 files not committed',
    ],
    [{ files: undefined, commits: undefined }, 'Not counted in time'],
    [
      { folder: undefined, files: undefined, commits: 1, wasPushed: true },
      '1 commit not pushed, in no folder, deleted on the remote',
    ],
  ])('%o', (fields, words) => {
    expect(workText(work(fields), Date.now())).toBe(`${words} · 3 days ago`);
  });
});
