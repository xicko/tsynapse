import type { AgentLeftover, AgentLeftoverList, Problem } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { computer, installFakeAgents } from '@/features/agents/testing/fake-agents';
import { createDevice } from '@/testing/device-fixture';
import { problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';

import { detailOf, summaryOf } from './left-by-agents-words';

const agents = installFakeAgents();
const { hub, known } = agents;
const gigabyte = 1_000_000_000;
const page = '/devices/left/desk';

const daysAgo = (days: number) => new Date(Date.now() - days * 86_400_000).toISOString();

const left = (name: string, fields: Partial<AgentLeftover> = {}): AgentLeftover => ({
  folder: `/projects/.worktrees/${name}`,
  repository: '/projects/shop',
  branch: name,
  changedAt: daysAgo(3),
  files: 0,
  commits: 0,
  ignored: [],
  ignoredCount: 0,
  ...fields,
});

const found = (
  items: readonly AgentLeftover[],
  fields: Partial<AgentLeftoverList> = {},
): AgentLeftoverList => ({ items, complete: true, weighing: false, ...fields });

function firstRow() {
  const [first] = screen.getAllByRole('button', { name: /changed 3 days ago$/ });
  if (!first) throw new Error('no worktree is shown');
  return within(first);
}
const asked = () => hub.requests.filter(({ path }) => path === '/agent-leftovers');

beforeEach(() => {
  const desk = createDevice({ id: 'desk', displayName: 'Desk', os: 'linux' });
  hub.answer('get', '/devices', { items: [desk] });
  hub.answer('get', '/devices/{deviceId}', desk);
  known.nodes = [
    computer('desk', {
      displayName: 'Desk',
      capabilities: ['agent', 'terminal'],
      disks: [{ freeBytes: 20 * gigabyte, totalBytes: 900 * gigabyte }],
      disksAt: daysAgo(0),
    }),
  ];
});

test('the page of a computer leads to what agents left there', async () => {
  hub.answer('get', '/agent-leftovers', found([left('cart', { sizeBytes: 4.1 * gigabyte })]));
  const app = await agents.open('/devices/desk');
  const row = await screen.findByRole('button', { name: 'Left by agents' });
  expect(asked()).toEqual([]);
  fireEvent.press(row);
  expect(await screen.findByText('1 worktree, 4.1 GB')).toBeOnTheScreen();
  expect(app.getPathname()).toBe(page);
  expect(asked().map(({ query }) => query['nodeId'])).toEqual(['desk']);
});

test('sizes come in while they are measured, and then the largest is first', async () => {
  jest.useFakeTimers();
  const answers = [
    found([left('small', { sizeBytes: gigabyte }), left('large')], { weighing: true }),
    found([left('small', { sizeBytes: gigabyte }), left('large', { sizeBytes: 2 * gigabyte })]),
  ];
  hub.answer(
    'get',
    '/agent-leftovers',
    () => answers[Math.min(asked().length, 2) - 1] ?? found([]),
  );
  await agents.open(page);
  expect(await screen.findByText('2 worktrees, 1 GB so far')).toBeOnTheScreen();
  expect(firstRow().getByText('small')).toBeOnTheScreen();
  expect(
    screen.getByRole('button', { name: 'small, 1 GB, All of it is merged · changed 3 days ago' }),
  ).toBeOnTheScreen();
  await act(() => jest.advanceTimersByTimeAsync(3_100));
  expect(await screen.findByText('2 worktrees, 3 GB')).toBeOnTheScreen();
  expect(firstRow().getByText('large')).toBeOnTheScreen();
  await act(() => jest.advanceTimersByTimeAsync(10_000));
  expect(asked()).toHaveLength(2);
  jest.useRealTimers();
});

test('a worktree that came later changes neither the order nor the sum', async () => {
  jest.useFakeTimers();
  const known = [
    left('small', { sizeBytes: gigabyte }),
    left('large', { sizeBytes: 2 * gigabyte }),
  ];
  const answers = [
    found([...known, left('later')]),
    found([...known, left('later', { sizeBytes: 3 * gigabyte })]),
  ];
  hub.answer(
    'get',
    '/agent-leftovers',
    () => answers[Math.min(asked().length, 2) - 1] ?? found([]),
  );
  await agents.open(page);
  expect(await screen.findByText('3 worktrees, 3 GB')).toBeOnTheScreen();
  expect(firstRow().getByText('large')).toBeOnTheScreen();
  await act(() => jest.advanceTimersByTimeAsync(3_100));
  expect(await screen.findByText('3 worktrees, 6 GB')).toBeOnTheScreen();
  await act(() => jest.advanceTimersByTimeAsync(10_000));
  expect(asked()).toHaveLength(2);
  jest.useRealTimers();
});

test('of many worktrees the largest are there at first, and the rest after a press', async () => {
  const many = Array.from({ length: 40 }, (_, index) =>
    left(`tree-${index + 1}`, { sizeBytes: (index + 1) * gigabyte }),
  );
  hub.answer('get', '/agent-leftovers', found(many));
  await agents.open(page);
  expect(await screen.findByText('tree-40')).toBeOnTheScreen();
  expect(screen.getByText('tree-31')).toBeOnTheScreen();
  expect(screen.queryByText('tree-30')).not.toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Show 30 more' }));
  expect(await screen.findByText('tree-1')).toBeOnTheScreen();
});

test('a worktree leads to its session and to a terminal in it', async () => {
  const session = agents.session({ title: 'Fix the cart' });
  hub.answer('get', '/agent-leftovers', found([left('cart', { sessionId: session.id })]));
  hub.answer('post', '/terminals', { id: 'one', nodeId: 'desk', createdAt: daysAgo(0) });
  await agents.open(page);
  fireEvent.press(await screen.findByRole('button', { name: /^cart, A session uses it/ }));
  expect(await screen.findByText('Open the session')).toBeOnTheScreen();
  fireEvent.press(screen.getByText('Open a terminal here'));
  await waitFor(() =>
    expect(hub.requests.findLast(({ method }) => method === 'POST')?.body).toMatchObject({
      nodeId: 'desk',
      directory: '/projects/.worktrees/cart',
    }),
  );
});

test('a computer that cannot answer says why', async () => {
  hub.respond('get', '/agent-leftovers', () =>
    problem(409, { type: 'urn:tsynapse:agents:older-node', detail: 'Update it.' }),
  );
  await agents.open(page);
  expect(await screen.findByText('Could not look for worktrees')).toBeOnTheScreen();
  expect(screen.getByText('Update it.')).toBeOnTheScreen();
});

test('a computer that is off is not asked', async () => {
  known.nodes = known.nodes.map((node) => ({ ...node, connected: false }));
  await agents.open(page);
  expect(await screen.findByText('Not connected')).toBeOnTheScreen();
  expect(asked()).toEqual([]);
});

const fullDisk: Problem = {
  kind: 'computer-disk',
  subject: 'desk',
  deviceId: 'desk',
  title: 'Only 20 GB free on Desk',
  detail: 'The disk has 900 GB.',
  action: 'Empty the bin there.',
  since: daysAgo(0),
  urgent: true,
  muted: false,
};

test('a full disk names the three largest', async () => {
  hub.answer('get', '/problems', { items: [fullDisk], kinds: [] });
  hub.answer(
    'get',
    '/agent-leftovers',
    found([
      left('one', { sizeBytes: gigabyte }),
      left('two', { sizeBytes: 2 * gigabyte }),
      left('three', { sizeBytes: 3 * gigabyte }),
      left('four', { sizeBytes: 4 * gigabyte }),
    ]),
  );
  const app = await agents.open('/hub');
  expect(
    await screen.findByText(
      'The largest that agents left there: four (4 GB), three (3 GB), two (2 GB).',
    ),
  ).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Left by agents on Desk' }));
  await waitFor(() => expect(app.getPathname()).toBe(page));
});

test.each([
  ['something', [left('one', { sizeBytes: gigabyte })]],
  ['nothing', []],
])('a card of a full disk keeps its height when %s is found late', async (_, items) => {
  hub.answer('get', '/problems', { items: [fullDisk], kinds: [] });
  const gate = createGate();
  hub.answer('get', '/agent-leftovers', async () => {
    await gate.pass();
    return found(items);
  });
  await agents.open('/hub');
  expect(await screen.findByRole('button', { name: 'Left by agents on Desk' })).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByText('Asking the hub…')).not.toBeOnTheScreen());
  gate.open();
  await agents.wait(500);
  expect(screen.getByRole('button', { name: 'Left by agents on Desk' })).toBeOnTheScreen();
  expect(screen.queryByText(/^The largest that agents left there/)).not.toBeOnTheScreen();
});

describe('the words of a row', () => {
  test.each([
    [
      { files: 1, commits: 2, ignoredCount: 3 },
      '1 file not committed, 2 commits not merged, 3 files that Git ignores',
    ],
    [{ commits: undefined }, 'No main branch to compare with'],
    [{ locked: true, unread: true, commits: undefined }, 'Locked in Git, could not be read'],
    [{ sessionId: 'one', files: 2 }, 'A session uses it, 2 files not committed'],
  ])('%o', (fields, words) => {
    expect(detailOf(left('cart', fields), Date.now())).toBe(`${words} · changed 3 days ago`);
  });

  test('nothing measured yet is no size', () => {
    expect(summaryOf(found([left('cart')], { weighing: true }))).toBe('1 worktree, measuring…');
    expect(summaryOf(found([]))).toBe('No worktrees');
  });
});
