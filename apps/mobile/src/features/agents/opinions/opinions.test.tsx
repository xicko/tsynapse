import type { AgentOpinion, AgentOpinionChoices, AgentSession } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import type { ReceivedRequest } from '@/testing/fake-hub';

import { computer, idOf, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const choicesPath = '/agent-sessions/{sessionId}/opinion-choices';
const opinionsPath = '/agent-sessions/{sessionId}/opinions';
const ask = 'Ask the other agent for a second opinion';
const answer = 5;

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const askButtons = () => screen.queryAllByRole('button', { name: ask });

const choices: AgentOpinionChoices = {
  items: [
    { provider: 'codex', left: 61.6 },
    { provider: 'claude', same: true, left: 40 },
  ],
  textTokens: 3_200,
};

const opinionOn = (fields: Partial<AgentOpinion> = {}): AgentOpinion => ({
  sessionId: idOf(900),
  provider: 'codex',
  state: 'done',
  text: '**No.** The `cart` is still read twice.\n\n1. `cart.ts:12` reads it again.',
  createdAt: '2026-01-02T03:10:00Z',
  sequence: answer,
  ...fields,
});

function finished(fields: Partial<AgentSession> = {}): AgentSession {
  const session = agents.session({ state: 'idle', title: 'Checkout', ...fields });
  agents.write(
    session,
    { kind: 'prompt', text: 'Fix the checkout test' },
    { text: 'The cart is empty.' },
    { kind: 'state', text: 'idle' },
    { kind: 'prompt', text: 'Then fix it' },
    { text: 'It is fixed.' },
    { kind: 'state', text: 'idle' },
  );
  return session;
}

function judge(session: AgentSession, ...opinions: readonly AgentOpinion[]) {
  hub.answer('get', opinionsPath, { items: opinions });
  agents.change(session, { opinions: opinions.length });
}

function takesQuestions(session: AgentSession) {
  const received: ReceivedRequest[] = [];
  hub.respond('post', opinionsPath, (request) => {
    received.push(request);
    const made = opinionOn({ state: 'working', text: '', ...(request.body as object) });
    judge(session, made);
    return Response.json(made, { status: 201 });
  });
  return received;
}

async function open(session: AgentSession) {
  await agents.open(`/agents/${session.id}`);
  await screen.findByText('It is fixed.');
}

beforeEach(() => {
  hub.answer('get', choicesPath, choices);
  hub.answer('get', opinionsPath, { items: [] });
});

test('another agent is asked, and its answer stands folded below', async () => {
  const session = finished();
  const received = takesQuestions(session);
  await open(session);
  await hub.connect();
  await waitFor(() => expect(askButtons()).toHaveLength(1));
  fireEvent.press(button(ask));

  expect(await screen.findByRole('radio', { name: 'Codex. 62% left' })).toBeChecked();
  expect(
    screen.getByRole('radio', { name: 'Claude Code, in a new session. 40% left' }),
  ).not.toBeChecked();
  expect(screen.getByText('Reads about 3k tokens, and the files that it opens.')).toBeOnTheScreen();
  expect(
    screen.getByText('The task, the answer and the changes go to OpenAI. It only reads.'),
  ).toBeOnTheScreen();
  expect(received).toHaveLength(0);

  fireEvent.press(button('Ask'));
  expect(await screen.findByRole('button', { name: 'Codex looks at it' })).toBeOnTheScreen();
  expect(received.map(({ body }) => body)).toEqual([{ provider: 'codex', sequence: answer }]);
  await waitFor(() => expect(button(ask)).toBeDisabled());

  judge(session, opinionOn());
  agents.announce(session);
  const folded = await screen.findByRole('button', {
    name: 'Second opinion of Codex. No. The cart is still read twice. cart.ts:12 reads it again.',
  });
  expect(screen.queryByRole('button', { name: 'Copy opinion' })).toBeNull();
  await waitFor(() => expect(button(ask)).toBeEnabled());

  fireEvent.press(folded);
  expect(await screen.findByRole('button', { name: 'Copy opinion' })).toBeOnTheScreen();
  expect(button('Second opinion of Codex')).toBeExpanded();
});

test('what the last ones took is said before', async () => {
  const usual = { input: 9_000, output: 4_000, cacheRead: 90_000, cacheWrite: 30_000 };
  hub.answer('get', choicesPath, { ...choices, items: [{ provider: 'codex', usual }] });
  await open(finished());
  await waitFor(() => expect(askButtons()).toHaveLength(1));
  fireEvent.press(button(ask));
  expect(
    await screen.findByText('Takes about 43k tokens, as the last ones did.'),
  ).toBeOnTheScreen();
});

test('the agent that is chosen stays chosen when another one has more room', async () => {
  const session = finished();
  const received = takesQuestions(session);
  await open(session);
  await hub.connect();
  await waitFor(() => expect(askButtons()).toHaveLength(1));
  fireEvent.press(button(ask));
  expect(await screen.findByRole('radio', { name: 'Codex. 62% left' })).toBeChecked();

  const items = [
    { provider: 'claude', same: true, left: 40 },
    { provider: 'codex', left: 12 },
  ];
  hub.answer('get', choicesPath, { ...choices, items });
  hub.disconnect();
  await agents.wait(5_000);
  await hub.connect();
  expect(await screen.findByRole('radio', { name: 'Codex. 12% left' })).toBeChecked();
  fireEvent.press(button('Ask'));
  await waitFor(() => expect(received).toHaveLength(1));
  expect(received[0]?.body).toEqual({ provider: 'codex', sequence: answer });
});

test('when nobody has room it says so', async () => {
  const obstacle = 'less than 10 % of its limit is left';
  hub.answer('get', choicesPath, {
    ...choices,
    items: [
      { provider: 'codex', left: 4, obstacle },
      { provider: 'claude', same: true, left: 2, obstacle },
    ],
  });
  const session = finished();
  const received = takesQuestions(session);
  await open(session);
  await waitFor(() => expect(askButtons()).toHaveLength(1));
  fireEvent.press(button(ask));
  expect(await screen.findByText('Nobody can look at it now')).toBeOnTheScreen();
  expect(
    screen.getByText(
      'Codex: Less than 10 % of its limit is left.\nClaude Code: Less than 10 % of its limit is left.',
    ),
  ).toBeOnTheScreen();
  expect(button('Ask')).toBeDisabled();
  expect(received).toHaveLength(0);
});

test('an older hub asks for its update', async () => {
  hub.fail('get', choicesPath, 404, { detail: 'nothing is here' });
  await open(finished());
  await waitFor(() => expect(askButtons()).toHaveLength(1));
  fireEvent.press(button(ask));
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
});

test('a computer that is away is not asked who has room', async () => {
  agents.known.nodes = [computer('desk', { connected: false })];
  await open(finished());
  await waitFor(() => expect(askButtons()).toHaveLength(1));
  fireEvent.press(button(ask));
  await screen.findByRole('heading', { name: 'Second opinion' });
  expect(hub.requests.some(({ path }) => path.endsWith('/opinion-choices'))).toBe(false);
});

test.each<[string, Partial<AgentSession>]>([
  ['while the agent works', { state: 'working' }],
  ['without its worktree', { worktree: { from: 'main', directory: '/w', removed: true } }],
  ['on an opinion itself', { begunBy: 'opinion' }],
])('nobody can be asked %s', async (_, fields) => {
  await open(finished(fields));
  await agents.wait(1_000);
  expect(askButtons()).toHaveLength(0);
});

test('an opinion that failed says why and leads to its session', async () => {
  const session = finished();
  const opinion = agents.session({
    state: 'failed',
    begunBy: 'opinion',
    title: 'Second opinion on Checkout',
    opinionOf: { sessionId: session.id, sequence: answer, title: 'Checkout' },
  });
  judge(
    session,
    opinionOn({ sessionId: opinion.id, state: 'failed', text: '', failure: 'no login' }),
  );
  await open(session);
  fireEvent.press(
    await screen.findByRole('button', { name: 'Second opinion of Codex. No login.' }),
  );
  expect(
    await screen.findByRole('button', { name: 'Second opinion on “Checkout”' }),
  ).toBeOnTheScreen();
});

test('a plan that waits can be looked at, and shows only what is about it', async () => {
  const session = agents.session({ state: 'waiting', planning: true });
  const plan = agents.approval(session, { kind: 'plan', tool: 'plan', summary: '# Move the shop' });
  judge(session, opinionOn({ text: 'About the answer.' }));
  const received = takesQuestions(session);
  await agents.open(`/agents/approvals/${plan.id}`);
  await screen.findByRole('heading', { name: 'Move the shop' });
  await agents.wait(1_000);
  expect(screen.queryByText('About the answer.')).toBeNull();
  fireEvent.press(button(ask));
  expect(
    await screen.findByText('The task and the plan go to OpenAI. It only reads.'),
  ).toBeOnTheScreen();
  hub.answer('get', opinionsPath, { items: [] });
  fireEvent.press(button('Ask'));
  await waitFor(() => expect(received).toHaveLength(1));
  expect(received[0]?.body).toEqual({ provider: 'codex', approvalId: plan.id });
});

test('news of an opinion bring it into no list', async () => {
  const session = finished();
  const opinion = agents.session({
    state: 'working',
    begunBy: 'opinion',
    title: 'Not in the list',
  });
  await agents.open('/agents');
  await screen.findByText(session.title);
  await hub.connect();
  const asked = () => hub.requests.filter(({ path }) => path === `/agent-sessions/${opinion.id}`);
  agents.announce(opinion);
  await waitFor(() => expect(asked()).toHaveLength(1));
  await agents.wait(3_000);
  expect(screen.queryByText('Not in the list')).toBeNull();
});
