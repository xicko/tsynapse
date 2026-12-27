import type { AgentSession } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { confirm } from '@tsynapse/ui';

import { createGate } from '@/testing/gate';

import { installFakeAgents } from '../testing/fake-agents';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const sure = jest.mocked(confirm);
const agents = installFakeAgents();
const { hub } = agents;

const interruptPath = '/agent-sessions/{sessionId}/interrupt';
const stopPath = '/agent-sessions/{sessionId}/stop';
const stopButton = () => screen.findByRole('button', { name: 'Stop this turn' });

async function openSession(fields: Partial<AgentSession> = {}) {
  const session = agents.session(fields);
  await agents.open(`/agents/${session.id}`);
  await hub.connect();
  return session;
}

function answerStop(session: AgentSession) {
  hub.answer('post', stopPath, () => {
    agents.change(session, { state: 'stopped' });
    return undefined;
  });
}

beforeEach(() => sure.mockReset());

test('one press stops the turn and keeps the agent', async () => {
  const session = await openSession();
  let seen: unknown;
  hub.answer('post', interruptPath, ({ body }) => {
    seen = body;
    agents.change(session, { state: 'idle' });
    return undefined;
  });
  fireEvent.press(await stopButton());
  await waitFor(() => expect(hub.countOf('post', interruptPath)).toBe(1));
  expect(seen).toEqual({ seenThrough: session.lastSequence });
  expect(await screen.findByText('Your turn')).toBeOnTheScreen();
  expect(await stopButton()).toBeDisabled();
  expect(screen.getByLabelText('Message to the agent')).toBeEnabled();
  expect(sure).not.toHaveBeenCalled();
  expect(hub.countOf('post', stopPath)).toBe(0);
});

test('the button waits until the agent has stopped, and works again for the next turn', async () => {
  const session = await openSession();
  const slow = createGate();
  hub.answer('post', interruptPath, async () => {
    await slow.pass();
    return undefined;
  });
  fireEvent.press(await stopButton());
  fireEvent.press(await stopButton());
  await waitFor(() => expect(slow.wasReached()).toBe(true));
  slow.open();
  await agents.wait(1_000);
  expect(await stopButton()).toBeDisabled();
  expect(hub.countOf('post', interruptPath)).toBe(1);
  agents.write(session, { kind: 'state', text: 'idle' }, { kind: 'prompt', text: 'Continue' });
  hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
  await waitFor(async () => expect(await stopButton()).toBeEnabled());
});

test('a press that comes after the turn says so, and stops the next one when pressed again', async () => {
  await openSession();
  const detail = 'the turn that you saw is over, and the agent works on the next one';
  hub.fail('post', interruptPath, 409, { detail });
  fireEvent.press(await stopButton());
  expect(await screen.findByText(new RegExp(detail.slice(1)))).toBeOnTheScreen();
  expect(await stopButton()).toBeEnabled();
  expect(sure).not.toHaveBeenCalled();
});

test('an agent that rests has no turn to stop', async () => {
  await openSession({ state: 'idle' });
  expect(await stopButton()).toBeDisabled();
});

test.each([
  ['an old computer', 409, { type: 'urn:tsynapse:agents:older-node' }],
  ['an old hub', 404, {}],
])('%s offers to end the whole agent instead', async (_, status, details) => {
  const session = await openSession();
  hub.fail('post', interruptPath, status, details);
  answerStop(session);
  sure.mockResolvedValueOnce(false);
  fireEvent.press(await stopButton());
  await waitFor(() =>
    expect(sure).toHaveBeenCalledWith(expect.objectContaining({ title: 'End the whole agent?' })),
  );
  expect(hub.countOf('post', stopPath)).toBe(0);
  expect(screen.queryByText('Stop: failed')).toBeNull();
  sure.mockResolvedValueOnce(true);
  fireEvent.press(await stopButton());
  expect(
    await screen.findByRole('button', { name: 'Start again with the same settings' }),
  ).toBeOnTheScreen();
  expect(hub.countOf('post', stopPath)).toBe(1);
});

test('a turn that could not be stopped says why', async () => {
  await openSession();
  hub.fail('post', interruptPath, 503, { detail: 'the computer is not connected' });
  fireEvent.press(await stopButton());
  expect(await screen.findByText('the computer is not connected')).toBeOnTheScreen();
  expect(await stopButton()).toBeEnabled();
});

test('the whole agent ends from the details, after a second look', async () => {
  const session = await openSession({ state: 'idle' });
  answerStop(session);
  expect(screen.queryByRole('button', { name: 'End the agent' })).toBeNull();
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
  const end = screen.getByRole('button', { name: 'End the agent' });
  sure.mockResolvedValueOnce(false);
  fireEvent.press(end);
  await agents.wait(1_000);
  expect(sure).toHaveBeenCalledWith(expect.objectContaining({ title: 'End this agent?' }));
  expect(hub.countOf('post', stopPath)).toBe(0);
  sure.mockResolvedValueOnce(true);
  fireEvent.press(end);
  expect(
    await screen.findByRole('button', { name: 'Start again with the same settings' }),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'End the agent' })).toBeNull();
  expect(hub.countOf('post', stopPath)).toBe(1);
});
