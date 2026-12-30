import type { AgentProvider, AgentSession, ChangeAgentSettingsInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { sheetToClose } from '@/testing/sheet-to-close';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const settingsPath = '/agent-sessions/{sessionId}/settings';
const messagesPath = '/agent-sessions/{sessionId}/messages';
const all = ['settings', 'room', 'commands', 'files'];
const button = (name: string | RegExp) => screen.findByRole('button', { name });
const choice = (name: string | RegExp) => screen.findByRole('radio', { name });
const changeIt = /^Change this session/;

function offer(fields: Partial<AgentProvider> = {}) {
  agents.known.providers = {
    items: [
      {
        nodeId: 'desk',
        name: 'claude',
        version: '2.1.0',
        directories: ['/home/me'],
        offers: all,
        efforts: ['low', 'high'],
        models: [
          { id: 'opus', name: 'Opus', efforts: ['low', 'high', 'max'] },
          { id: 'haiku', name: 'Haiku', efforts: ['low'] },
        ],
        ...fields,
      },
    ],
    problems: [],
  };
}

async function openSession(fields: Partial<AgentSession> = {}) {
  const session = agents.session({ state: 'idle', begunPolicy: 'ask', ...fields });
  hub.answer('patch', settingsPath, ({ body }) => {
    agents.change(session, body as ChangeAgentSettingsInputBody);
    return agents.known.sessions.find(({ id }) => id === session.id) ?? session;
  });
  await agents.open(`/agents/${session.id}`);
  await screen.findByLabelText('Message to the agent');
  return session;
}

const sent = (method: string) =>
  hub.requests.filter((request) => request.method === method).map(({ body }) => body);

test('the model and the effort change without a further question', async () => {
  offer();
  await openSession();
  expect(await button('Change this session. Default model')).toBeOnTheScreen();
  expect(await button('Change what it may do. Ask first')).toBeOnTheScreen();
  fireEvent.press(await button(changeIt));
  fireEvent.press(await choice('Opus'));
  fireEvent.press(await choice('Max'));
  fireEvent.press(await button('Change'));
  await sheetToClose('Change this session');
  expect(sent('PATCH')).toEqual([{ model: 'opus', effort: 'max' }]);
  expect(await button('Change this session. Opus · Max')).toBeOnTheScreen();
});

test('a model that knows less effort takes its highest', async () => {
  offer();
  await openSession({ model: 'opus', effort: 'max' });
  fireEvent.press(await button(changeIt));
  expect(screen.queryByRole('radio', { name: 'Default' })).toBeNull();
  fireEvent.press(await choice('Haiku'));
  expect(await choice('Low')).toBeChecked();
  fireEvent.press(await button('Change'));
  await waitFor(() => expect(sent('PATCH')).toEqual([{ model: 'haiku', effort: 'low' }]));
});

test('more permission than at the start is asked for once more, in the words of the start form', async () => {
  offer();
  await openSession();
  fireEvent.press(await button(changeIt));
  fireEvent.press(await choice(/^Change files on its own/));
  fireEvent.press(await button('Change'));
  const question = 'Change files on its own?';
  expect(await screen.findByText(question)).toBeOnTheScreen();
  expect(
    screen.getByText(
      /^Changes files in its folder without asking\. .* began with “Ask me first”\.$/,
    ),
  ).toBeOnTheScreen();
  const sheet = within(screen.getByTestId('confirm-sheet'));
  fireEvent.press(sheet.getByRole('button', { name: 'Cancel' }));
  await sheetToClose(question);
  expect(sent('PATCH')).toEqual([]);

  fireEvent.press(await button('Change'));
  fireEvent.press(await button('Allow it'));
  await waitFor(() => expect(sent('PATCH')).toEqual([{ approvalPolicy: 'edit' }]));
  expect(await button('Change what it may do. Change files')).toBeOnTheScreen();
});

test('less permission, and what the session began with, need no question', async () => {
  offer();
  await openSession({ begunPolicy: 'edit' });
  fireEvent.press(await button(changeIt));
  fireEvent.press(await choice(/^Change files on its own/));
  fireEvent.press(await button('Change'));
  await waitFor(() => expect(sent('PATCH')).toEqual([{ approvalPolicy: 'edit' }]));
});

test('a refusal stays in the sheet and says what helps', async () => {
  offer();
  await openSession({ state: 'working' });
  const detail = 'The agent takes this change only while it is idle.';
  hub.fail('patch', settingsPath, 409, { type: 'urn:tsynapse:agents:only-at-rest', detail });
  fireEvent.press(await button(changeIt));
  fireEvent.press(await choice(/^Only read/));
  fireEvent.press(await button('Change'));
  expect(await screen.findByText(detail)).toBeOnTheScreen();
  expect(screen.getByText('Change this session')).toBeOnTheScreen();
});

test('an agent that still plans is not offered to only read', async () => {
  offer();
  await openSession({ planning: true });
  fireEvent.press(await button(changeIt));
  expect(await choice(/^Ask me first/)).toBeChecked();
  expect(screen.queryByRole('radio', { name: /^Only read/ })).toBeNull();
  fireEvent.press(await choice(/^Change files on its own/));
  fireEvent.press(await button('Change'));
  fireEvent.press(await button('Allow it'));
  await waitFor(() => expect(sent('PATCH')).toEqual([{ approvalPolicy: 'edit' }]));
});

test('nothing changed is nothing sent', async () => {
  offer();
  await openSession();
  fireEvent.press(await button(changeIt));
  fireEvent.press(await button('Change'));
  await sheetToClose('Change this session');
  expect(sent('PATCH')).toEqual([]);
});

test('an older computer shows the settings but offers no change', async () => {
  await openSession({ model: 'opus' });
  expect(await screen.findByText('opus')).toBeOnTheScreen();
  expect(screen.getByLabelText('Ask first')).toBeOnTheScreen();
  await agents.wait(500);
  expect(screen.queryByRole('button', { name: changeIt })).toBeNull();
  expect(screen.queryByRole('button', { name: 'Space and limits' })).toBeNull();
});

test('an older hub shows no line at all', async () => {
  offer();
  const session = agents.session({ state: 'idle' });
  await agents.open(`/agents/${session.id}`);
  await screen.findByLabelText('Message to the agent');
  await agents.wait(500);
  expect(screen.queryByText(/asks first/)).toBeNull();
});

describe('the room of the conversation', () => {
  const room = { used: 81_000, size: 200_000 };
  const full = '41% of the conversation is used';

  test('shows as a share, and making room sends the command of the agent', async () => {
    offer();
    const session = await openSession({ room, lastSequence: 12 });
    hub.answer('post', messagesPath, { queued: false });
    fireEvent.press(await button(full));
    expect(await screen.findByText('81k of 200k tokens')).toBeOnTheScreen();
    expect(screen.queryByText('Your subscription')).toBeNull();
    fireEvent.press(await button('Make space'));
    await sheetToClose('Space and limits');
    expect(sent('POST')).toEqual([{ text: '/compact' }]);
    agents.change(session, { room: { used: 8_000, size: 200_000 } });
    await hub.connect();
    hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
    expect(await button('4% of the conversation is used')).toBeOnTheScreen();
  });

  test('says what fills it when the agent tells', async () => {
    offer();
    const session = await openSession({ room });
    hub.answer('get', '/agent-sessions/{sessionId}/room', {
      size: 200_000,
      parts: [
        { kind: 'messages', tokens: 14_000 },
        { kind: 'later' as 'other', tokens: 700 },
        { kind: 'free', tokens: 119_000 },
      ],
    });
    fireEvent.press(await button(full));
    expect(await screen.findByText('What you and the agent wrote')).toBeOnTheScreen();
    for (const text of ['14k', 'Everything else', '700', 'Free', '119k']) {
      expect(screen.getByText(text)).toBeOnTheScreen();
    }
    expect(hub.requests.some(({ path }) => path === `/agent-sessions/${session.id}/room`)).toBe(
      true,
    );
  });

  test('says nothing more when the agent does not tell', async () => {
    offer();
    await openSession({ room });
    hub.answer('get', '/agent-sessions/{sessionId}/room', { size: 0, parts: [] });
    fireEvent.press(await button(full));
    expect(await screen.findByText('81k of 200k tokens')).toBeOnTheScreen();
    await agents.wait(500);
    expect(screen.queryByText('What fills it')).toBeNull();
  });

  test('cannot be made in the middle of a turn', async () => {
    offer();
    await openSession({ room, state: 'working' });
    fireEvent.press(await button(full));
    expect(await button('Make space')).toBeDisabled();
    expect(screen.getByText(/The agent has to finish its turn first/)).toBeOnTheScreen();
  });

  test('comes with the limits of the subscription, fresh every time', async () => {
    offer({ limits: [{ name: '5 hours', used: 12 }] });
    await openSession();
    const ring = await button('Space and limits');
    offer({
      limits: [
        { name: '5 hours', used: 42, resetsAt: new Date(Date.now() + 2 * 3_600_000).toISOString() },
        { name: '7 days', used: 91 },
      ],
    });
    fireEvent.press(ring);
    expect(await screen.findByText('42% used')).toBeOnTheScreen();
    expect(screen.getByText('Starts again in 2 h')).toBeOnTheScreen();
    expect(screen.getByText('91% used')).toBeOnTheScreen();
    expect(screen.getByText('The agent reports it after its next answer.')).toBeOnTheScreen();
  });
});
