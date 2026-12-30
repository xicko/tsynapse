import type { AgentSession, WaitingMessage } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { useDraftStore } from '@/drafts/draft-store';

import { idOf, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const messagesPath = '/agent-sessions/{sessionId}/messages';
const suggestedMessage = 'Run the tests';
let waiting: WaitingMessage[] = [];

const chip = (text = suggestedMessage) =>
  screen.queryByRole('button', { name: `Write the suggested message: ${text}` });
const field = () => screen.getByLabelText('Message to the agent');
const textInField = () => field().props['value'] as unknown;
const sent = () =>
  hub.requests.filter(({ path, method }) => method === 'post' && path.endsWith('/messages'));

async function openWith(fields: Partial<AgentSession>) {
  const session = agents.session({ state: 'idle', ...fields });
  agents.writeMany(session, 3);
  await agents.open(`/agents/${session.id}`);
  await hub.connect();
  await screen.findByText('event 3');
  return session;
}

function news(session: AgentSession, fields: Partial<AgentSession>) {
  agents.change(session, fields);
  act(() => hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } }));
}

beforeEach(() => {
  waiting = [];
  useDraftStore.setState({ texts: {} });
  hub.answer('get', messagesPath, () => ({ items: waiting }));
});

test('a press writes the suggested message into the field and does not send it', async () => {
  await openWith({ suggestedMessage });
  await waitFor(() => expect(chip()).toBeOnTheScreen());
  fireEvent.press(screen.getByRole('button', { name: /Run the tests/ }));
  await waitFor(() => expect(textInField()).toBe(suggestedMessage));
  expect(chip()).toBeNull();
  expect(sent()).toEqual([]);
});

test('it goes when somebody types, and only the next answer brings one again', async () => {
  const session = await openWith({ suggestedMessage });
  await waitFor(() => expect(chip()).toBeOnTheScreen());
  fireEvent.changeText(field(), 'N');
  await waitFor(() => expect(chip()).not.toBeOnTheScreen());
  fireEvent.changeText(field(), '');
  await waitFor(() => expect(textInField()).toBe(''));
  expect(chip()).toBeNull();
  news(session, { state: 'working', suggestedMessage: '' });
  await screen.findByRole('button', { name: 'Stop this turn' });
  news(session, { state: 'idle', suggestedMessage });
  await waitFor(() => expect(chip()).toBeOnTheScreen());
});

test.each<[string, Partial<AgentSession>]>([
  ['while the agent works', { state: 'working', suggestedMessage }],
  ['after its end', { state: 'stopped', suggestedMessage }],
  ['without one', {}],
])('%s nothing is suggested', async (_when, fields) => {
  await openWith(fields);
  expect(screen.queryByRole('button', { name: /suggested message/ })).toBeNull();
});

test('a message that waits for the computer takes the place of the suggestion', async () => {
  waiting = [
    { id: idOf(901), text: 'Continue', createdBy: 'phone', createdAt: new Date().toISOString() },
  ];
  await openWith({ suggestedMessage });
  expect(await screen.findByRole('button', { name: '1 waits for desk' })).toBeOnTheScreen();
  expect(chip()).toBeNull();
});
