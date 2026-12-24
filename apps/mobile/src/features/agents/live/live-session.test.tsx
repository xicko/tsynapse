import type { AgentSession } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { router } from 'expo-router';
import { AppState } from 'react-native';

import { installFakeAppState } from '@/testing/fake-app-state';

import { sessionHref } from '../agent-routes';
import * as timelineRows from '../sessions/timeline-rows';
import { installFakeAgents } from '../testing/fake-agents';
import { liveSocket, liveSockets, sendLive } from '../testing/fake-live';

const agents = installFakeAgents();
const appState = installFakeAppState();
let drawnRows: jest.SpiedFunction<typeof timelineRows.timelineRows>;

const answer = 'The checkout test fails because the cart is empty.';

async function openWorking(fields: Partial<AgentSession> = {}) {
  const session = agents.session(fields);
  agents.write(session, { kind: 'prompt', text: 'Fix the checkout test' });
  await agents.open(`/agents/${session.id}`);
  await screen.findByText('Fix the checkout test');
  await agents.hub.connect();
  return session;
}

async function openWatched(fields: Partial<AgentSession> = {}) {
  const session = await openWorking(fields);
  sendLive(session, { type: 'snapshot' });
  return session;
}

function store(session: AgentSession, ...events: Parameters<typeof agents.write>[1][]) {
  agents.write(session, ...events);
  agents.announceEvents(session);
}

function change(session: AgentSession, state: AgentSession['state']) {
  agents.change(session, { state });
  agents.hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
}

const settled = () => agents.wait(2_000);
const shown = (text: string) =>
  within(screen.getByTestId('timeline')).queryAllByText(text, { includeHiddenElements: false });
const isShown = (text: string) => shown(text).length === 1;

function rowsWith(text: string): readonly number[] {
  return drawnRows.mock.results.map(({ value }) => {
    const rows = value as ReturnType<typeof timelineRows.timelineRows>;
    return rows.filter((row) => {
      if (row.kind !== 'live') return row.events.some((event) => event.text === text);
      return row.id === '1-1' || row.event?.text === text;
    }).length;
  });
}

beforeEach(() => {
  drawnRows = jest.spyOn(timelineRows, 'timelineRows');
});

describe('the answer appears while it is written', () => {
  test('from the first words on, and the calm line steps aside', async () => {
    const session = await openWatched();
    await settled();
    expect(isShown('Working')).toBe(true);
    sendLive(session, { type: 'open', id: '1-1', kind: 'message', text: 'The checkout' });
    expect(isShown('The checkout')).toBe(true);
    expect(isShown('Working')).toBe(false);
    sendLive(session, { type: 'text', id: '1-1', text: ' test fails' });
    await settled();
    expect(isShown('The checkout test fails')).toBe(true);
  });

  test('a page opened in the middle of an answer shows what is there', async () => {
    const session = await openWorking();
    sendLive(session, {
      type: 'snapshot',
      blocks: [{ id: '1-1', kind: 'message', text: 'The checkout test' }],
    });
    expect(isShown('The checkout test')).toBe(true);
  });
});

describe('the stored message takes over', () => {
  const write = (session: AgentSession) =>
    sendLive(
      session,
      { type: 'open', id: '1-1', kind: 'message', text: 'The checkout' },
      { type: 'text', id: '1-1', text: answer.slice('The checkout'.length) },
    );

  async function expectOneRowThroughout() {
    await settled();
    expect(isShown(answer)).toBe(true);
    expect(new Set(rowsWith(answer))).toEqual(new Set([1]));
  }

  test('when done comes first', async () => {
    const session = await openWatched();
    write(session);
    drawnRows.mockClear();
    sendLive(session, { type: 'done', id: '1-1', sequence: 2 });
    await settled();
    expect(isShown(answer)).toBe(true);
    store(session, { text: answer });
    await expectOneRowThroughout();
  });

  test('when the event comes first', async () => {
    const session = await openWatched();
    write(session);
    drawnRows.mockClear();
    store(session, { text: answer });
    await expectOneRowThroughout();
    sendLive(session, { type: 'done', id: '1-1', sequence: 2 });
    await expectOneRowThroughout();
  });

  test('when the connection was lost before the end', async () => {
    const session = await openWatched();
    sendLive(session, { type: 'open', id: '1-1', kind: 'message', text: 'The' });
    act(() => liveSocket(session).drop());
    drawnRows.mockClear();
    store(session, { text: answer });
    await expectOneRowThroughout();
    sendLive(session, { type: 'snapshot', ended: [{ id: '1-1', sequence: 2 }] });
    await expectOneRowThroughout();
  });

  test('and what follows goes on below it', async () => {
    const session = await openWatched();
    write(session);
    sendLive(session, { type: 'done', id: '1-1', sequence: 2 });
    store(session, { text: answer }, { kind: 'tool', tool: 'Bash', detail: 'command: pnpm test' });
    await settled();
    const { data } = screen.getByTestId('timeline').props as { data: readonly object[] };
    expect(data).toMatchObject([
      { kind: 'event', key: '1' },
      { kind: 'live', id: '1-1', event: { sequence: 2 } },
      { kind: 'steps', key: '3' },
    ]);
    expect(isShown(answer)).toBe(true);
    expect(isShown('Working')).toBe(true);
  });

  test('a long answer keeps its height until the page is opened again', async () => {
    const lines = Array.from({ length: 60 }, (_, index) => `line ${index + 1}`).join('\n');
    const session = await openWatched();
    sendLive(session, { type: 'open', id: '1-1', kind: 'message', text: lines });
    sendLive(session, { type: 'done', id: '1-1', sequence: 2 });
    store(session, { text: lines });
    await settled();
    expect(isShown(lines)).toBe(true);
    expect(screen.queryByText('Show 20 more lines')).toBeNull();
  });
});

test('a lost connection in the middle of an answer leaves no gap and no repeat', async () => {
  const session = await openWatched();
  sendLive(session, { type: 'open', id: '1-1', kind: 'message', text: 'one two ' });
  act(() => liveSocket(session).drop());
  expect(isShown('one two')).toBe(true);
  await agents.wait(1_000);
  expect(liveSockets(session)).toHaveLength(2);
  expect(isShown('one two')).toBe(true);
  sendLive(session, {
    type: 'snapshot',
    blocks: [{ id: '1-1', kind: 'message', text: 'one two three four ' }],
  });
  sendLive(session, { type: 'text', id: '1-1', text: 'five' });
  await settled();
  expect(isShown('one two three four five')).toBe(true);
});

test('an answer that was thrown away folds away', async () => {
  const session = await openWatched();
  sendLive(session, { type: 'open', id: '1-1', kind: 'message', text: 'The wrong way' });
  sendLive(session, { type: 'done', id: '1-1' });
  expect(shown('The wrong way')).toEqual([]);
  await settled();
  expect(screen.queryByText('The wrong way', { includeHiddenElements: true })).toBeNull();
  expect(isShown('Working')).toBe(true);
});

test('what an agent thinks is one quiet line that can be opened', async () => {
  const session = await openWatched();
  sendLive(session, { type: 'open', id: '1-1', kind: 'thinking', text: 'The cart may be empty' });
  await settled();
  expect(isShown('Thinking')).toBe(true);
  expect(shown('The cart may be empty')).toEqual([]);
  fireEvent.press(screen.getByRole('button', { name: 'Show what the agent thinks' }));
  expect(isShown('The cart may be empty')).toBe(true);
  sendLive(session, { type: 'text', id: '1-1', text: ', or full' });
  expect(isShown('The cart may be empty, or full')).toBe(true);
  sendLive(session, { type: 'done', id: '1-1' });
  await settled();
  expect(shown('The cart may be empty, or full')).toEqual([]);
  expect(isShown('Working')).toBe(true);
});

test('the last lines a command prints are shown while it runs', async () => {
  const session = await openWatched();
  const lines = Array.from({ length: 20 }, (_, index) => `test ${index + 1} passed`);
  sendLive(session, { type: 'open', id: '1-1', kind: 'output', text: `${lines.join('\n')}\n` });
  await settled();
  expect(isShown(lines.slice(-6).join('\n'))).toBe(true);
  sendLive(session, { type: 'text', id: '1-1', text: 'all passed\n' });
  expect(screen.getByText(/all passed$/)).toBeOnTheScreen();
  sendLive(session, { type: 'done', id: '1-1', sequence: 2 });
  await settled();
  expect(screen.queryByText(/all passed$/)).toBeNull();
});

describe('nobody is told to send more than what is read', () => {
  test('a session that rests is not watched', async () => {
    const session = await openWorking({ state: 'idle' });
    await settled();
    expect(liveSockets(session)).toHaveLength(0);
    expect(shown('Working')).toEqual([]);
  });

  test('the socket ends with the turn and comes back with the next one', async () => {
    const session = await openWatched();
    change(session, 'idle');
    await settled();
    expect(liveSocket(session).closed).toBe(true);
    change(session, 'working');
    await settled();
    expect(liveSockets(session)).toHaveLength(2);
    expect(liveSocket(session).closed).toBe(false);
  });

  test('the socket is open only while the page is in front', async () => {
    const session = await openWatched();
    act(() => router.push('/agents/new'));
    await settled();
    expect(liveSocket(session).closed).toBe(true);
    act(() => router.back());
    await settled();
    expect(liveSockets(session)).toHaveLength(2);
    act(() => router.replace(sessionHref(agents.session({ state: 'idle' }).id)));
    await settled();
    expect(liveSocket(session).closed).toBe(true);
  });

  test('the socket ends while the app is in the background', async () => {
    const session = await openWatched();
    const before = AppState.currentState;
    AppState.currentState = 'background';
    appState.change('background');
    expect(liveSocket(session).closed).toBe(true);
    AppState.currentState = before;
    appState.change('active');
    expect(liveSockets(session)).toHaveLength(2);
  });
});

test('what is left of a turn that ended without its last words folds away', async () => {
  const session = await openWatched();
  sendLive(session, { type: 'open', id: '1-1', kind: 'message', text: 'Half a sent' });
  store(session, { kind: 'state', text: 'stopped' });
  change(session, 'stopped');
  await waitFor(() => expect(liveSocket(session).closed).toBe(true));
  await settled();
  expect(screen.queryByText('Half a sent', { includeHiddenElements: true })).toBeNull();
});

test('an old hub or an old computer still works, without live text', async () => {
  const session = await openWorking();
  act(() => liveSocket(session).end(1006));
  await settled();
  expect(isShown('Working')).toBe(true);
  act(() => liveSocket(session).end(4004));
  store(session, { text: answer });
  await settled();
  expect(isShown(answer)).toBe(true);
  const asked = liveSockets(session).length;
  await agents.wait(300_000);
  expect(liveSockets(session)).toHaveLength(asked);
});
