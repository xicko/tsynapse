import type { WaitingMessage } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, idOf, installFakeAgents } from '../testing/fake-agents';
import { openGlance } from '../testing/message-field';

const agents = installFakeAgents();
const { hub } = agents;
const messagesPath = '/agent-sessions/{sessionId}/messages';
const messagePath = '/agent-sessions/{sessionId}/messages/{messageId}';
const glance = '1 waits for desk';
const heading = 'Waits until desk is back, for at most 24 hours';
let waiting: WaitingMessage[] = [];

const waits = (number: number, text: string): WaitingMessage => ({
  id: idOf(number),
  text,
  createdBy: 'phone',
  createdAt: new Date().toISOString(),
});

beforeEach(() => {
  waiting = [];
  agents.known.nodes = [computer('desk', { connected: false })];
  hub.answer('get', messagesPath, () => ({ items: waiting }));
});

test('a message for a computer that is away waits until it is back', async () => {
  const session = agents.session({ state: 'idle' });
  hub.answer('post', messagesPath, () => {
    waiting = [waits(901, 'Continue')];
    return { queued: true };
  });
  await agents.open(`/agents/${session.id}`);
  await hub.connect();
  const field = await screen.findByLabelText('Message to the agent');
  expect(screen.queryByText(heading)).toBeNull();
  fireEvent.changeText(field, 'Continue');
  fireEvent.press(screen.getByRole('button', { name: 'Send the message' }));
  await openGlance(/^1 waits for desk$/);
  expect(await screen.findByText(heading)).toBeOnTheScreen();
  expect(screen.getByText('Continue')).toBeOnTheScreen();
  await waitFor(() => expect(field.props['value']).toBe(''));

  waiting = [];
  act(() => hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } }));
  await waitFor(() => expect(screen.queryByText(heading)).not.toBeOnTheScreen());
  expect(screen.queryByRole('button', { name: glance })).not.toBeOnTheScreen();
});

test('a waiting message can be taken back, and its text stays as a draft', async () => {
  const session = agents.session({ state: 'idle' });
  waiting = [waits(901, 'first'), waits(902, 'second')];
  hub.answer('delete', messagePath, ({ path }) => {
    waiting = waiting.filter(({ id }) => !path.endsWith(id));
    return undefined;
  });
  await agents.open(`/agents/${session.id}`);
  await openGlance(/^2 wait for desk$/);
  fireEvent.press(await screen.findByRole('button', { name: 'Take back: first' }));
  await waitFor(() => expect(screen.queryByText('first')).not.toBeOnTheScreen());
  expect(screen.getByText('second')).toBeOnTheScreen();
  fireEvent.press(await screen.findByRole('button', { name: 'Keep as draft' }));
  const field = await screen.findByLabelText('Message to the agent');
  await waitFor(() => expect(field.props['value']).toBe('first'));
});

test('a message that was delivered in the meantime says so', async () => {
  const session = agents.session({ state: 'idle' });
  waiting = [waits(901, 'first')];
  hub.fail('delete', messagePath, 404, { detail: 'no such message waits' });
  await agents.open(`/agents/${session.id}`);
  await openGlance(/^1 waits for desk$/);
  const takeBack = await screen.findByRole('button', { name: 'Take back: first' });
  waiting = [];
  fireEvent.press(takeBack);
  expect(await screen.findByText('The message was not taken back')).toBeOnTheScreen();
  expect(screen.getByText(/^no such message waits/i)).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByText('first')).not.toBeOnTheScreen());
});

test('a hub that knows no waiting messages still shows the session', async () => {
  const session = agents.session({ state: 'idle' });
  hub.fail('get', messagesPath, 405, { detail: 'method not allowed' });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByLabelText('Message to the agent')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: glance })).toBeNull();
  expect(screen.queryByText('method not allowed')).toBeNull();
});
