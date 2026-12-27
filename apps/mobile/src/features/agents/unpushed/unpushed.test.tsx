import type { UnfinishedCode, UnfinishedCodeList } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';

import { computer, installFakeAgents } from '../testing/fake-agents';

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
  expect(on('attic').getByText('Looking…')).toBeOnTheScreen();
  slow.open();
  expect(await on('attic').findByText('Everything is pushed')).toBeOnTheScreen();
  expect(asked()).toEqual(['desk', 'attic']);
  expect(screen.getByText('cellar')).toBeOnTheScreen();
  expect(screen.getByText('Not connected.')).toBeOnTheScreen();
  expect(screen.queryByText('printer')).toBeNull();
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

test('a long list begins with the newest', async () => {
  known.nodes = known.nodes.slice(0, 1);
  answer({
    desk: () =>
      found(Array.from({ length: 7 }, (_, index) => work({ branch: `b${index}`, commits: 1 }))),
  });
  await open();
  expect(await screen.findByText('b4')).toBeOnTheScreen();
  expect(screen.queryByText('b5')).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'Show all 7 of shop on desk' }));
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
