import type { AgentSession, ForkAgentInputBody } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import type { ReceivedRequest } from '@/testing/fake-hub';

import { computer, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const pointPath = '/agent-sessions/{sessionId}/fork-points/{sequence}';
const forksPath = '/agent-sessions/{sessionId}/forks';
const goOn = 'Fork: continue from here in a new session';
const buttons = () => screen.queryAllByRole('button', { name: goOn });
const button = (name: string | RegExp) => screen.getByRole('button', { name });

function offer(...offers: NonNullable<(typeof agents.known.providers.items)[number]['offers']>) {
  agents.known.providers = {
    problems: [],
    items: [
      { nodeId: 'desk', name: 'claude', version: '2.1.0', directories: ['/home/me'], offers },
    ],
  };
}

function twoTurns(fields: Partial<AgentSession> = {}): AgentSession {
  const session = agents.session({ state: 'idle', title: 'Checkout', ...fields });
  agents.write(
    session,
    { kind: 'prompt', text: 'Fix the checkout test' },
    { text: 'The cart is empty.' },
    { kind: 'state', text: 'idle', forkable: true },
    { kind: 'prompt', text: 'Then fix it' },
    { text: 'It is fixed.' },
    { kind: 'state', text: 'idle', forkable: true },
  );
  return session;
}

async function open(session: AgentSession) {
  await agents.open(`/agents/${session.id}`);
  await screen.findByText('It is fixed.');
}

async function openSheet(session: AgentSession) {
  await open(session);
  await waitFor(() => expect(buttons()).toHaveLength(1));
  fireEvent.press(button(goOn));
  await screen.findByText('The files stay as they are');
}

function startsForks(source: AgentSession) {
  const received: ReceivedRequest[] = [];
  hub.respond('post', forksPath, (request) => {
    received.push(request);
    const { sequence, prompt } = request.body as ForkAgentInputBody;
    const link = { sequence, title: source.title };
    const made = agents.session({
      title: source.title,
      prompt,
      state: 'working',
      forkedFrom: { ...link, sessionId: source.id },
    });
    agents.write(made, { kind: 'prompt', text: prompt });
    agents.change(source, { forks: [{ ...link, sessionId: made.id }] });
    return Response.json(made, { status: 201 });
  });
  return received;
}

beforeEach(() => {
  offer('fork');
  hub.answer('get', pointPath, {});
});

describe('where a new session can begin', () => {
  test('only at the newest answer when the program cannot do more', async () => {
    await open(twoTurns());
    await waitFor(() => expect(buttons()).toHaveLength(1));
  });

  test('at every answer with a known place when the program can', async () => {
    offer('fork', 'fork_earlier');
    await open(twoTurns());
    await waitFor(() => expect(buttons()).toHaveLength(2));
  });

  test.each<[string, Partial<AgentSession>]>([
    ['while the agent works', { state: 'working' }],
    ['without its worktree', { worktree: { from: 'main', directory: '/w', removed: true } }],
  ])('nowhere %s', async (_, fields) => {
    await open(twoTurns(fields));
    await agents.wait(1_000);
    expect(buttons()).toHaveLength(0);
  });

  test('nowhere on a computer that does not offer it', async () => {
    offer();
    await open(twoTurns());
    await agents.wait(1_000);
    expect(buttons()).toHaveLength(0);
  });
});

test('the button of an answer that is no longer the newest keeps its place, disabled', async () => {
  const session = twoTurns();
  await open(session);
  await waitFor(() => expect(buttons()).toHaveLength(1));
  await hub.connect();
  agents.write(session, { kind: 'prompt', text: 'And now the next' });
  agents.change(session, { state: 'working' });
  agents.announceEvents(session);
  hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
  await screen.findByText('And now the next');
  await waitFor(() => expect(button(goOn)).toBeDisabled());
});

test('the new session opens and links to the answer, and the old one links to it', async () => {
  const source = twoTurns();
  const received = startsForks(source);
  await openSheet(source);
  expect(
    screen.getByText('The same folder, shop, with the files as they are now.'),
  ).toBeOnTheScreen();
  fireEvent.press(button('Start'));
  expect(await screen.findByText('Write what the agent does next.')).toBeOnTheScreen();
  expect(received).toHaveLength(0);

  fireEvent.changeText(screen.getByLabelText('First message'), 'Try it another way');
  fireEvent.press(button('Start'));
  const origin = await screen.findByRole('button', {
    name: 'Continued from “Checkout”',
  });
  expect(received.map(({ body }) => body)).toEqual([{ sequence: 5, prompt: 'Try it another way' }]);
  expect(screen.queryByText('The files stay as they are')).toBeNull();

  fireEvent.press(origin);
  expect(await screen.findByRole('button', { name: 'Continued in “Checkout”' })).toBeOnTheScreen();
});

test('a new session that ended before its answer came does not stay at work', async () => {
  const source = twoTurns();
  hub.respond('post', forksPath, () => {
    const made = agents.session({ title: 'The new one', state: 'working' });
    const answer = Response.json(made, { status: 201 });
    agents.write(made, { text: 'Done at once.' }, { kind: 'state', text: 'idle' });
    agents.change(made, { state: 'idle' });
    return answer;
  });
  await openSheet(source);
  await hub.connect();
  fireEvent.changeText(screen.getByLabelText('First message'), 'Say hello');
  fireEvent.press(button('Start'));
  expect(await screen.findByText('Done at once.')).toBeOnTheScreen();
  expect(await screen.findByText('Your turn')).toBeOnTheScreen();
});

test('a session with a worktree says that the new one gets its own', async () => {
  await openSheet(twoTurns({ worktree: { from: 'main', directory: '/w/one', branch: 'one' } }));
  expect(
    screen.getByText(/^A new worktree with the files .* without what Git ignores/),
  ).toBeOnTheScreen();
});

test('a conversation that is gone says so and starts nothing', async () => {
  hub.answer('get', pointPath, { obstacle: 'gone' });
  const source = twoTurns();
  const received = startsForks(source);
  await openSheet(source);
  expect(
    await screen.findByText('The conversation of this session is no longer on desk.'),
  ).toBeOnTheScreen();
  fireEvent.changeText(screen.getByLabelText('First message'), 'Continue');
  expect(button('Start')).toBeDisabled();
  fireEvent(screen.getByLabelText('First message'), 'keyPress', {
    nativeEvent: { key: 'Enter', ctrlKey: true },
    preventDefault: () => undefined,
  });
  await agents.wait(1_000);
  expect(received).toHaveLength(0);
});

test('a computer that is away is not asked, and the new session can start when it is back', async () => {
  agents.known.nodes = [computer('desk', { connected: false })];
  await openSheet(twoTurns());
  expect(
    screen.getByText('The new session can start when the computer is back.'),
  ).toBeOnTheScreen();
  expect(button('Start')).toBeDisabled();
  expect(hub.countOf('get', pointPath)).toBe(0);
  agents.known.nodes = [computer('desk')];
  act(() => hub.publish({ type: 'node.updated', data: { nodeId: 'desk' } }));
  await waitFor(() => expect(button('Start')).toBeEnabled());
  expect(hub.countOf('get', pointPath)).toBe(1);
});

test('a start that failed keeps the message, and starts again as the same one', async () => {
  const source = twoTurns();
  const keys: (string | null)[] = [];
  hub.respond('post', forksPath, ({ headers }) => {
    keys.push(headers.get('Idempotency-Key'));
    return Response.json(
      { status: 409, detail: 'The agent still works on this answer.' },
      { status: 409, headers: { 'content-type': 'application/problem+json' } },
    );
  });
  await openSheet(source);
  fireEvent.changeText(screen.getByLabelText('First message'), 'Try it another way');
  fireEvent.press(button('Start'));
  expect(await screen.findByText('The agent still works on this answer.')).toBeOnTheScreen();
  expect(screen.getByLabelText('First message')).toHaveProp('value', 'Try it another way');
  await waitFor(() => expect(button('Start')).toBeEnabled());
  fireEvent.press(button('Start'));
  await waitFor(() => expect(keys).toHaveLength(2));
  expect(keys[0]).toMatch(/^[0-9A-Za-z_-]{8,64}$/);
  expect(keys[1]).toBe(keys[0]);
});
