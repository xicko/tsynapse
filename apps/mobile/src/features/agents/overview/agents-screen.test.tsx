import type { AgentSession } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { storage, storageKeys } from '@/storage/storage';
import { createGate } from '@/testing/gate';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { installFakeAgents } from '../testing/fake-agents';

import { projectOf } from '../projects/project-words';

import { arrangeProjects, type ListedProject } from './arrange-projects';
import { savedSeen, useSeenStore } from './seen-store';

const agents = installFakeAgents();
const { hub } = agents;

const openList = () => agents.open('/agents');
const agentsTab = () => screen.getByRole('tab', { name: /^Agents/ });

function headingsAndCards(): readonly string[] {
  return within(screen.getByTestId('agents-list'))
    .getAllByText(/^(Needs your answer|Working now|Since you looked|Earlier|title .*)$/)
    .map(({ props }) => String(props['children']));
}

const looked = (session: AgentSession, sequence: number) =>
  act(() => useSeenStore.getState().look(hub.url, session.id, sequence));

test('puts what needs an answer first, then what runs, then news, then the rest', async () => {
  const old = agents.session({ title: 'title old', state: 'idle', lastSequence: 4 });
  const news = agents.session({ title: 'title news', state: 'failed', lastSequence: 9 });
  const running = agents.session({ title: 'title running', state: 'working' });
  agents.approval(running);
  looked(old, 4);
  looked(news, 5);
  await openList();
  await screen.findByText('Needs your answer');
  expect(headingsAndCards()).toEqual([
    'Needs your answer',
    'Working now',
    'title running',
    'Since you looked',
    'title news',
    'Earlier',
    'title old',
  ]);
});

test('a row says what was asked and whether the agent works, without a name for it', async () => {
  const unnamed = { title: 'claude in shop', prompt: 'Count the shoes' };
  agents.session({ ...unnamed, state: 'working' });
  agents.session({ ...unnamed, prompt: 'Paint the door', state: 'idle' });
  await openList();
  expect(await screen.findByText('Count the shoes')).toBeOnTheScreen();
  expect(screen.getByText('Paint the door')).toBeOnTheScreen();
  expect(screen.queryByText('claude in shop')).toBeNull();
  expect(screen.getAllByText('Working')).toHaveLength(1);
});

test('an agent that failed names its computer, and what went wrong is heard too', async () => {
  const failed = { title: 'title broken', state: 'failed', failure: 'The program ended.' } as const;
  agents.session(failed);
  await openList();
  const row = await screen.findByRole('button', { name: /^title broken, Failed, The program/ });
  expect(within(row).getByText('desk · The program ended.')).toBeOnTheScreen();
});

test('an approval on the list leads to its own page and is never answered from the list', async () => {
  const session = agents.session({ state: 'waiting' });
  const approval = agents.approval(session, { summary: 'command: rm -rf build' });
  const app = await openList();
  expect(await screen.findByText('desk · rm -rf build')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^(Allow|Deny)/ })).toBeNull();
  fireEvent.press(
    await screen.findByRole('button', {
      name: 'Review the request for Bash, desk · shop · Claude Code',
    }),
  );
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/approvals/${approval.id}`));
});

test('the request that expires first comes first', async () => {
  const session = agents.session({ state: 'waiting' });
  const inMinutes = (minutes: number) => new Date(Date.now() + minutes * 60_000).toISOString();
  agents.approval(session, { tool: 'Second', expiresAt: inMinutes(6) });
  agents.approval(session, { tool: 'First', expiresAt: inMinutes(2) });
  agents.approval(session, { tool: 'Third', expiresAt: inMinutes(9) });
  await openList();
  await screen.findByText('First');
  const tools = screen
    .getAllByText(/^(First|Second|Third)$/)
    .map(({ props }) => String(props['children']));
  expect(tools).toEqual(['First', 'Second', 'Third']);
});

test('an agent that has run for weeks stays on top although many newer ones ended', async () => {
  agents.session({ title: 'title old and running', state: 'working' });
  for (let count = 0; count < 45; count += 1) agents.session({ state: 'idle' });
  await openList();
  expect(await screen.findByText('title old and running')).toBeOnTheScreen();
});

test('an old agent that finishes stays on the first page, as news', async () => {
  const old = agents.session({ title: 'title old', state: 'working', lastSequence: 4 });
  looked(old, 4);
  for (let count = 0; count < 45; count += 1) agents.session({ state: 'idle' });
  await openList();
  await screen.findByText('Working now');
  await hub.connect();
  agents.change(old, { state: 'idle', lastSequence: 9, updatedAt: new Date().toISOString() });
  hub.publish({ type: 'agent.session.updated', data: { sessionId: old.id } });
  await screen.findByText('Since you looked');
  expect(headingsAndCards().slice(0, 3)).toEqual(['Since you looked', 'title old', 'Earlier']);
});

test('the tab shows on every screen how many requests wait, and follows changes', async () => {
  const session = agents.session({ state: 'waiting' });
  const first = agents.approval(session);
  await agents.open('/devices');
  await waitFor(() => expect(agentsTab()).toHaveAccessibleName('Agents, 1 request waits'));
  await hub.connect();
  agents.announceApproval(agents.approval(session));
  await waitFor(() =>
    expect(agentsTab()).toHaveAccessibleName('Agents, 2 requests wait, 1 at work'),
  );
  for (const approval of agents.known.approvals) agents.settle(approval, { status: 'denied' });
  agents.announceApproval(first);
  await waitFor(() => expect(agentsTab()).toHaveAccessibleName('Agents, 1 at work'));
});

test('without a computer the page offers to add one, and nothing that needs one', async () => {
  agents.known.nodes = [];
  await openList();
  expect(await screen.findByText('No agents yet')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Add a computer' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Start an agent' })).toBeNull();
  expect(screen.queryByRole('button', { name: 'Ask anything' })).toBeNull();
  expect(screen.queryByLabelText('Search agents')).toBeNull();
});

test('an empty list says what to do and leads to the start', async () => {
  const app = await openList();
  expect(await screen.findByText('No agents yet')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Start an agent' }));
  await waitFor(() => expect(app.getPathname()).toBe('/agents/start'));
});

test('a failure is explained, and what did load stays usable', async () => {
  const session = agents.session({ title: 'title running' });
  agents.approval(session);
  hub.fail('get', '/agent-approvals', 500, { detail: 'the database is away' });
  await openList();
  expect(await screen.findByText('Did not load: requests of agents')).toBeOnTheScreen();
  expect(screen.getByText('title running')).toBeOnTheScreen();
});

test('a new attempt for what did not load leaves the rest and the message in place', async () => {
  const session = agents.session({ title: 'title running' });
  agents.approval(session);
  hub.fail('get', '/agent-approvals', 422, { detail: 'the database is away' });
  await openList();
  await screen.findByText('Did not load: requests of agents');
  const slow = createGate();
  hub.answer('get', '/agent-approvals', async () => {
    await slow.pass();
    return { items: agents.known.approvals };
  });
  await agents.wait(16_000);
  expect(slow.wasReached()).toBe(true);
  expect(screen.getByText('title running')).toBeOnTheScreen();
  expect(screen.getByText('Did not load: requests of agents')).toBeOnTheScreen();
  slow.open();
  expect(await screen.findByText('Needs your answer')).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByText(/^Did not load/)).not.toBeOnTheScreen());
});

test('without a hub it says so instead of showing an empty list', async () => {
  hub.reachable = false;
  await openList();
  expect(await screen.findByText('The hub cannot be reached')).toBeOnTheScreen();
  expect(screen.queryByText('No agents yet')).toBeNull();
});

describe('what is new', () => {
  const session = (fields: Partial<AgentSession>) => agents.session({ state: 'idle', ...fields });
  const names = (items: readonly ListedProject[]) => items.map(({ project }) => project.name);

  test('nothing is new the first time the list is opened', async () => {
    session({ title: 'title before' });
    await openList();
    await screen.findByText('title before');
    expect(headingsAndCards()).toEqual(['Earlier', 'title before']);
  });

  test('a session is new when it went on after the owner looked', () => {
    const seen = { since: Date.parse('2026-01-02T03:04:10.5Z'), sequences: {} };
    const before = session({ title: 'before', updatedAt: '2026-01-02T03:04:10.49Z' });
    const after = session({ title: 'after', updatedAt: '2026-01-02T03:04:11Z' });
    const known = session({ title: 'known', lastSequence: 7, updatedAt: '2027-01-02T03:04:05Z' });
    const { news, earlier } = arrangeProjects([before, after, known].map(projectOf), {
      ...seen,
      sequences: { [known.id]: 7 },
    });
    expect(names(news)).toEqual(['after']);
    expect(names(earlier)).toEqual(['known', 'before']);
  });

  test('two lists that overlap show a session once, in its newer form', () => {
    const older = session({ title: 'older', updatedAt: '2026-01-02T03:04:05Z' });
    const newer = {
      ...older,
      title: 'newer',
      state: 'working',
      updatedAt: '2026-01-02T03:04:05.5Z',
    };
    const { running, earlier } = arrangeProjects(
      [older, newer as AgentSession, older].map(projectOf),
      undefined,
    );
    expect(names(running)).toEqual(['newer']);
    expect(earlier).toEqual([]);
  });

  test('is remembered over a restart, and damaged data is ignored', () => {
    const one = session({});
    looked(one, 3);
    looked(one, 2);
    expect(savedSeen()[hub.url]?.sequences).toEqual({ [one.id]: 3 });
    for (const damaged of ['', '{', 'null', '7', '[1]', `{"${hub.url}":{"since":"x"}}`]) {
      storage.set(storageKeys.agentsSeen, damaged);
      expect(savedSeen()).toEqual({});
    }
  });
});

describe('in a wide window', () => {
  const card = (name: RegExp) => screen.findByRole('button', { name });
  const isCurrent = async (name: RegExp) => (await card(name)).props['aria-current'] as unknown;

  beforeEach(() => resizeWindow(1280));
  afterEach(restoreWindow);

  test('a session opens beside the list and stays in its group while it is read', async () => {
    const news = agents.session({ title: 'title news', state: 'idle', lastSequence: 9 });
    const other = agents.session({ title: 'title other', state: 'idle', lastSequence: 3 });
    looked(news, 5);
    looked(other, 3);
    const app = await openList();
    fireEvent.press(await card(/^title news/));
    await waitFor(() => expect(app.getPathnameWithParams()).toBe(`/agents?show=${news.id}`));
    expect(await screen.findByRole('heading', { name: 'title news' })).toBeOnTheScreen();
    expect(await isCurrent(/^title news, /)).toBe(true);
    expect(await isCurrent(/^title other, /)).toBe(false);
    looked(news, 9);
    expect(headingsAndCards()).toEqual([
      'Since you looked',
      'title news',
      'Earlier',
      'title other',
    ]);
    fireEvent.press(await card(/^title other/));
    await waitFor(() =>
      expect(headingsAndCards()).toEqual(['Earlier', 'title other', 'title news']),
    );
  });

  test('a request opens beside the list and leads to its session', async () => {
    const session = agents.session({ title: 'title asks', state: 'waiting' });
    const approval = agents.approval(session, { summary: 'command: rm -rf build' });
    const app = await openList();
    fireEvent.press(await card(/^Review the request/));
    await waitFor(() => expect(app.getPathnameWithParams()).toBe(`/agents?request=${approval.id}`));
    fireEvent.press(await card(/^Open the session$/));
    await waitFor(() => expect(app.getPathnameWithParams()).toBe(`/agents?show=${session.id}`));
    expect(await screen.findByRole('heading', { name: 'title asks' })).toBeOnTheScreen();
  });

  test('a notification about a request leads there too', async () => {
    const session = agents.session({ state: 'waiting' });
    const approval = agents.approval(session);
    await agents.open(`/agents/approvals/${approval.id}`);
    expect(await screen.findByRole('heading', { name: 'Request' })).toBeOnTheScreen();
    expect(await isCurrent(/^Review the request/)).toBe(true);
  });
});
