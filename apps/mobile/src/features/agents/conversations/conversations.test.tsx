import type {
  AgentConversation,
  AgentConversationHit,
  AgentConversationMessage,
  AgentConversationSearch,
} from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';

import { computer, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub, known } = agents;

const conversation = (title: string, fields: Partial<AgentConversation> = {}) => ({
  id: `id-${title.replaceAll(' ', '-')}`,
  provider: 'claude',
  title,
  directory: '/work/shop',
  changedAt: '2026-01-02T03:04:05Z',
  ...fields,
});
const byTitle = (title: string): AgentConversationHit => ({ conversation: conversation(title) });
const found = (
  items: readonly AgentConversationHit[],
  fields: Partial<AgentConversationSearch> = {},
): AgentConversationSearch => ({ items, complete: true, elsewhere: 0, ...fields });

const asked = () =>
  hub.requests.filter(({ path }) => path === '/agent-conversations').map(({ query }) => query);
const on = (name: string) => within(screen.getByLabelText(name));
const answerOf = async (name: string) => within(await screen.findByLabelText(name));

type Answers = Readonly<Record<string, () => unknown>>;

function answer(byComputer: Answers) {
  hub.respond('get', '/agent-conversations', async ({ query }) => {
    const respond = byComputer[query['nodeId'] ?? ''];
    if (!respond) throw new Error('A computer was asked that should not be');
    const answered = await respond();
    return answered instanceof Response ? answered : Response.json(answered);
  });
}

beforeEach(() => {
  hub.answer('get', '/agent-search', { items: [] });
  known.nodes = [
    computer('desk'),
    computer('attic'),
    computer('cellar', { connected: false }),
    computer('office', { capabilities: ['terminal'] }),
  ];
});

test('each computer with agents is asked, below what the hub found', async () => {
  const session = agents.session({ title: 'Cart in tsynapse' });
  hub.answer('get', '/agent-search', { items: [{ session }] });
  const slow = createGate();
  answer({
    desk: () => found([byTitle('Cart in a terminal')], { elsewhere: 2 }),
    attic: async () => {
      await slow.pass();
      return found([], { outdated: true, complete: false });
    },
  });
  await agents.open('/agents?q=cart');
  expect(await screen.findByRole('button', { name: /^Cart in tsynapse/ })).toBeOnTheScreen();
  expect(
    await screen.findByRole('button', { name: /^Read, Cart in a terminal, Claude Code · shop/ }),
  ).toBeOnTheScreen();
  expect(on('desk').getByText('1 found')).toBeOnTheScreen();
  expect(on('desk').getByText(/^2 conversations in folders that are not open/)).toBeOnTheScreen();
  expect(screen.getByText('Searching attic…')).toBeOnTheScreen();
  act(() => slow.open());
  expect((await answerOf('attic')).getByText('Not searched')).toBeOnTheScreen();
  expect(screen.getByText('cellar')).toBeOnTheScreen();
  expect(screen.queryByText('office')).toBeNull();
  expect(asked()).toEqual([
    { nodeId: 'desk', query: 'cart' },
    { nodeId: 'attic', query: 'cart' },
  ]);
});

test('an older hub says that it needs an update, and no button asks it again', async () => {
  known.nodes = [computer('desk')];
  answer({ desk: () => problem(404, { detail: 'no route for GET' }) });
  await agents.open('/agents?q=cart');
  expect(await on('desk').findByText('The hub needs an update for this.')).toBeOnTheScreen();
  expect(screen.queryByText(/no route/i)).toBeNull();
  expect(screen.queryByRole('button', { name: 'Ask desk again' })).toBeNull();
});

test('many agents do not hide the computers, and one letter asks none of them', async () => {
  const sessions = Array.from({ length: 9 }, (_, index) => agents.session({ title: `t${index}` }));
  hub.answer('get', '/agent-search', { items: sessions.map((session) => ({ session })) });
  answer({ desk: () => found([]), attic: () => problem(503, { detail: 'it is away' }) });
  await agents.open('/agents?q=c');
  expect(await screen.findByRole('button', { name: /^t8/ })).toBeOnTheScreen();
  expect(screen.queryByText('On your computers')).toBeNull();
  fireEvent.changeText(screen.getByRole('searchbox', { name: 'Search agents' }), 'cart');
  expect(await screen.findByText('On your computers')).toBeOnTheScreen();
  expect((await answerOf('desk')).getByText('Nothing found')).toBeOnTheScreen();
  expect(
    (await answerOf('attic')).getByRole('button', { name: 'Ask attic again' }),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^t8/ })).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'Show more agents' }));
  expect(await screen.findByRole('button', { name: /^t8/ })).toBeOnTheScreen();
});

const said = (position: number, fields: Partial<AgentConversationMessage> = {}) => ({
  position,
  kind: 'message' as const,
  text: `said at ${position}`,
  ...fields,
});

test('a hit opens at what was said, and leads on in both directions', async () => {
  answer({
    desk: () =>
      found([
        {
          conversation: conversation('Cart in a terminal'),
          excerpt: { position: 500, kind: 'message', before: 'the ', match: 'cart', after: '' },
        },
      ]),
    attic: () => found([]),
  });
  hub.answer('get', '/agent-conversations/{conversationId}', ({ query }) => {
    const part = { conversation: conversation('Cart in a terminal') };
    if (query['before'] === '500') {
      return { ...part, items: [said(0, { kind: 'prompt', text: 'Add it up' })], from: 500 };
    }
    if (query['from'] === '900') return { ...part, items: [said(900, { steps: 3 })], before: 900 };
    return { ...part, items: [said(500), said(700)], before: 500, from: 900 };
  });
  const app = await agents.open('/agents?q=cart');
  fireEvent.press(await screen.findByRole('button', { name: /^Read, Cart in a terminal/ }));
  await waitFor(() =>
    expect(app.getPathname()).toBe('/agents/conversations/desk/id-Cart-in-a-terminal'),
  );
  expect(await screen.findByText('said at 500')).toBeOnTheScreen();
  expect(screen.getByText(/^Claude Code on desk, /)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Show earlier' }));
  expect(await screen.findByText('Add it up')).toBeOnTheScreen();
  expect(screen.getByText('The start of the conversation')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Show later' }));
  expect(await screen.findByText('said at 900')).toBeOnTheScreen();
  expect(screen.getByText('Used 3 tools')).toBeOnTheScreen();
  expect(screen.getByText('The end of the conversation')).toBeOnTheScreen();
});

test('a computer that is off says so instead of an empty page', async () => {
  hub.fail('get', '/agent-conversations/{conversationId}', 503, {
    detail: 'desk is not connected',
  });
  await agents.open('/agents/conversations/desk/one');
  expect(await screen.findByText('Could not read the conversation')).toBeOnTheScreen();
  expect(screen.getByText(/desk is not connected/i)).toBeOnTheScreen();
});

test('a message goes on with a copy in a new session, once for each press', async () => {
  const made = agents.session({ title: 'Cart in a terminal', conversationFrom: 'one' });
  hub.answer('get', '/agent-conversations/{conversationId}', {
    conversation: conversation('Cart in a terminal', { id: 'one' }),
    items: [said(0)],
  });
  hub.fail('post', '/agent-conversations/{conversationId}/sessions', 409, {
    detail: 'The agent on this computer is too old to continue from an answer. Update it.',
  });
  const app = await agents.open('/agents/conversations/desk/one');
  const field = await screen.findByLabelText('Continue with Claude Code');
  const send = () => screen.getByRole('button', { name: 'Continue in a new session' });
  expect(send()).toBeDisabled();
  fireEvent.changeText(field, 'And the shipping?');
  fireEvent.press(send());
  expect(await screen.findByText(/too old to continue/)).toBeOnTheScreen();
  expect(field).toHaveDisplayValue('And the shipping?');

  hub.answer('post', '/agent-conversations/{conversationId}/sessions', made);
  fireEvent.press(send());
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${made.id}`));
  const sent = hub.requests.filter(({ method }) => method === 'POST');
  expect(sent.map(({ body }) => body)).toEqual([
    { nodeId: 'desk', prompt: 'And the shipping?' },
    { nodeId: 'desk', prompt: 'And the shipping?' },
  ]);
  fireEvent.press(await screen.findByRole('button', { name: /^Continued from a conversation/ }));
  await waitFor(() => expect(app.getPathname()).toBe('/agents/conversations/desk/one'));
});
