import type { AgentSession } from '@tsynapse/api';
import { screen, waitFor, within } from '@testing-library/react-native';
import { StateRing } from '@tsynapse/ui';
import type { ComponentProps } from 'react';

import { installFakeAppState } from '@/testing/fake-app-state';

import { installFakeAgents } from '../testing/fake-agents';
import { sendLive } from '../testing/fake-live';

const agents = installFakeAgents();
const { hub } = agents;
const appState = installFakeAppState();

const run = { tool: 'Bash', call: 'a', action: 'run', about: 'make test' } as const;
const read = { tool: 'Read', call: 'b', action: 'read', about: 'cart.ts' } as const;

async function open(fields: Partial<AgentSession> = {}) {
  const session = agents.session(fields);
  agents.write(session, { kind: 'prompt', text: 'Fix the checkout test' });
  await agents.open(`/agents/${session.id}`);
  await screen.findByText('Fix the checkout test');
  await hub.connect();
  if (session.state === 'working') sendLive(session, { type: 'snapshot' });
  return session;
}

function store(session: AgentSession, ...events: Parameters<typeof agents.write>[1][]) {
  agents.write(session, ...events);
  agents.announceEvents(session);
}

async function change(session: AgentSession, fields: Partial<AgentSession>) {
  agents.change(session, fields);
  hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
  await agents.wait(2_000);
}

async function end(session: AgentSession, state: AgentSession['state']) {
  store(session, { kind: 'state', text: state });
  await change(session, { state });
}

const line = (text: string | RegExp) =>
  within(screen.getByTestId('timeline')).queryAllByText(text, { includeHiddenElements: false })
    .length;
const lastSign = () => {
  const props: Partial<ComponentProps<typeof StateRing>> =
    screen.UNSAFE_getAllByType(StateRing).at(-1)?.props ?? {};
  return props.state;
};

test('the words follow what the agent does', async () => {
  const session = await open();
  expect(line('Working')).toBe(1);
  store(session, { kind: 'tool', ...run });
  await waitFor(() => expect(line('Running a command')).toBe(1));
  store(session, { kind: 'result', ...run }, { kind: 'tool', ...read });
  await waitFor(() => expect(line('Reading a file')).toBe(1));
  sendLive(session, { type: 'open', id: '1-1', kind: 'message', text: 'The cart' });
  expect(line('Writing')).toBe(1);
  sendLive(session, { type: 'done', id: '1-1' });
  sendLive(session, { type: 'open', id: '1-2', kind: 'thinking', text: 'Hm' });
  expect(line('Thinking')).toBe(1);
  expect(lastSign()).toBe('working');
});

test('a step that waits for the safety check says so until the check is over', async () => {
  const session = await open();
  store(session, { kind: 'tool', ...run });
  await waitFor(() => expect(line('Running a command')).toBe(1));
  sendLive(session, { type: 'open', id: '1-1', kind: 'checking', text: '' });
  expect(line('Checking if this step is safe')).toBe(1);
  expect(line('Running a command')).toBe(0);
  sendLive(session, { type: 'done', id: '1-1' });
  expect(line('Checking if this step is safe')).toBe(0);
  expect(line('Running a command')).toBe(1);
});

test('a short pause between two steps does not change the words', async () => {
  const session = await open();
  store(session, { kind: 'tool', ...run });
  await waitFor(() => expect(line('Running a command')).toBe(1));
  store(session, { kind: 'result', ...run });
  await agents.wait(200);
  expect(line('Running a command')).toBe(1);
  await agents.wait(1_000);
  expect(line('Working')).toBe(1);
});

test.each([
  ['idle', 'done', 'Done in 0:02'],
  ['failed', 'failed', 'Failed after 0:02'],
  ['stopped', 'stopped', 'Stopped after 0:02'],
] as const)('a turn that ends as %s says how long it took', async (state, sign, words) => {
  const session = await open();
  store(session, { text: 'Half way' });
  await end(session, state);
  expect(line(words)).toBe(1);
  expect(line('Working')).toBe(0);
  expect(lastSign()).toBe(sign);
});

test('the next turn takes the line back', async () => {
  const session = await open();
  await end(session, 'idle');
  expect(line(/^Done in/)).toBe(1);
  store(session, { kind: 'prompt', text: 'Now the other one' });
  await change(session, { state: 'working' });
  expect(line(/^Done in/)).toBe(0);
  expect(line('Working')).toBe(1);
  expect(lastSign()).toBe('working');
});

test.each([{ continues: 'limit' }, { unanswered: 'Bash' }, { helpers: 2 }] as const)(
  'a turn that is not really over is not called done: %j',
  async (fields) => {
    const session = await open();
    store(session, { kind: 'state', text: 'idle' });
    await change(session, { state: 'idle', ...fields });
    expect(line(/^Done/)).toBe(0);
  },
);

test('a session that ended before opens without a line', async () => {
  await open({ state: 'idle' });
  await agents.wait(2_000);
  expect(line(/^Done|^Working/)).toBe(0);
});

test('while the agent waits for an answer the line is away', async () => {
  const session = await open();
  await change(session, { state: 'waiting' });
  expect(line('Working')).toBe(0);
});

test('while the agent waits for the end of a usage limit the line is away', async () => {
  const session = await open();
  await change(session, { continues: 'limit' });
  expect(line('Working')).toBe(0);
  await change(session, { continues: undefined });
  expect(line('Working')).toBe(1);
});

const ago = (seconds: number) => new Date(Date.now() - seconds * 1_000).toISOString();
const soFar = () => {
  const [time] = within(screen.getByTestId('timeline')).queryAllByText(/^· \d+:\d\d$/);
  const [minutes = 0, seconds = 0] =
    (time?.props as { children: string } | undefined)?.children.slice(2).split(':').map(Number) ??
    [];
  return minutes * 60 + seconds;
};

test('from ten seconds on the line says for how long, and counts on', async () => {
  const session = await open();
  store(session, { kind: 'tool', ...run, at: ago(5) });
  await waitFor(() => expect(line('Running a command')).toBe(1));
  expect(soFar()).toBe(0);
  await agents.wait(7_000);
  const first = soFar();
  expect(first).toBeGreaterThan(10);
  await agents.wait(3_000);
  expect(soFar()).toBe(first + 3);
  store(session, { kind: 'result', ...run }, { kind: 'tool', ...read, at: ago(0) });
  await waitFor(() => expect(line('Reading a file')).toBe(1));
  expect(soFar()).toBe(0);
});

test('nothing counts in the background, and the time is right on coming back', async () => {
  const session = await open();
  store(session, { kind: 'tool', ...run, at: ago(60) });
  await waitFor(() => expect(soFar()).toBe(60));
  appState.change('background');
  await agents.wait(5_000);
  expect(soFar()).toBe(60);
  appState.change('active');
  expect(soFar()).toBeGreaterThanOrEqual(65);
});

test('a message sent during a step says when it is read, and the line keeps the step', async () => {
  const session = await open();
  store(session, { kind: 'tool', ...run }, { kind: 'prompt', text: 'Also the cart' });
  await screen.findByText('Also the cart');
  expect(line('Read when this step ends')).toBe(1);
  await agents.wait(2_000);
  expect(line('Running a command')).toBe(1);
  store(session, { kind: 'result', ...run });
  await agents.wait(2_000);
  expect(line('Read when this step ends')).toBe(0);
  expect(line('Also the cart')).toBe(1);
});
