import type {
  AgentMessageInputBody,
  AgentSession,
  EditMessageInputBody,
  WaitingMessage,
  WaitingMessageList,
} from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';

import { computer, idOf, installFakeAgents } from '../testing/fake-agents';
import { attachmentOf, installFakeAttachments } from '../testing/fake-attachments';
import { nextPhoto } from '../testing/fake-pictures';

import { savedWhen, useWhenStore } from './when-store';

jest.mock('expo-image-picker', () => jest.requireActual<object>('../testing/fake-pictures'));
jest.mock('expo-image-manipulator', () => jest.requireActual<object>('../testing/fake-pictures'));

const agents = installFakeAgents();
const { hub } = agents;
installFakeAttachments(hub);

const messagesPath = '/agent-sessions/{sessionId}/messages';
const messagePath = '/agent-sessions/{sessionId}/messages/{messageId}';
const sendPath = '/agent-sessions/{sessionId}/messages/{messageId}/send';
const one = 'Is sent after this turn';
const several = (count: number) => `${count} messages, one after each turn`;

let list: { items: WaitingMessage[]; held?: WaitingMessageList['held'] };

const queued = (
  number: number,
  text: string,
  fields: Partial<WaitingMessage> = {},
): WaitingMessage => ({
  id: idOf(number),
  text,
  createdBy: 'phone',
  createdAt: new Date().toISOString(),
  afterTurn: true,
  revision: 1,
  ...fields,
});

const field = () => screen.findByLabelText('Message to the agent');
const button = (name: string | RegExp) => screen.getByRole('button', { name });
const choice = (name: string) => screen.findByRole('radio', { name });

function bodiesOf<Body>(method: string, end: RegExp): Body[] {
  return hub.requests
    .filter((request) => request.method === method && end.test(request.path))
    .map(({ body }) => body as Body);
}
const sent = () => bodiesOf<AgentMessageInputBody>('POST', /\/messages$/);
const edits = () => bodiesOf<EditMessageInputBody>('PATCH', /\/messages\/[^/]+$/);

function offer(...offers: string[]) {
  agents.known.providers = {
    items: [
      {
        nodeId: 'desk',
        name: 'claude',
        version: '2.1.0',
        directories: ['/home/me/projects'],
        offers,
      },
    ],
    problems: [],
  };
}

async function openSession(fields: Partial<AgentSession> = {}) {
  const session = agents.session(fields);
  await agents.open(`/agents/${session.id}`);
  await hub.connect();
  await field();
  return session;
}

const announce = (session: AgentSession) =>
  act(() => hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } }));

const type = async (text: string) => fireEvent.changeText(await field(), text);

async function write(text: string) {
  await type(text);
  fireEvent.press(button('Send the message'));
}

async function unfold() {
  fireEvent.press(
    await screen.findByRole('button', { name: /one after each turn/, expanded: false }),
  );
}

beforeEach(() => {
  list = { items: [] };
  offer('queue');
  hub.answer('get', messagesPath, () => list);
  hub.answer('patch', messagePath, (request) => {
    const { text, revision } = request.body as EditMessageInputBody;
    list.items = list.items.map((message) =>
      request.path.endsWith(message.id) && text !== undefined
        ? { ...message, text, revision: revision + 1 }
        : message,
    );
    return list.items.find(({ id }) => request.path.endsWith(id)) ?? queued(1, '');
  });
});

test('a message goes into the running turn, or after it when the owner says so', async () => {
  await openSession();
  hub.answer('post', messagesPath, ({ body }) => {
    const { text, when } = body as AgentMessageInputBody;
    if (when === 'after_turn') list.items = [...list.items, queued(901, text)];
    return { queued: when === 'after_turn' };
  });
  expect(screen.queryByRole('radio', { name: 'Now' })).toBeNull();
  await type('Use the other port');
  expect(await choice('Now')).toBeChecked();
  fireEvent.press(button('Send the message'));
  await waitFor(() => expect(sent()).toEqual([{ text: 'Use the other port' }]));
  await waitFor(async () => expect((await field()).props['value']).toBe(''));
  await waitFor(() => expect(screen.queryByRole('radio', { name: 'Now' })).not.toBeOnTheScreen());

  await type('Then write the tests');
  fireEvent.press(await choice('After this turn'));
  expect(await choice('After this turn')).toBeChecked();
  fireEvent.press(button('Send the message'));
  await waitFor(() =>
    expect(sent()[1]).toEqual({ text: 'Then write the tests', when: 'after_turn' }),
  );
  expect(await screen.findByText(one)).toBeOnTheScreen();
  expect(button('Edit: Then write the tests')).toBeOnTheScreen();
  expect(savedWhen()).toBe('after_turn');
});

test('an agent that rests gets every message at once', async () => {
  useWhenStore.setState({ wanted: 'after_turn' });
  await openSession({ state: 'idle' });
  hub.answer('post', messagesPath, { queued: false });
  expect(screen.queryByRole('radio', { name: 'After this turn' })).not.toBeOnTheScreen();
  await write('Continue');
  await waitFor(() => expect(sent()).toEqual([{ text: 'Continue' }]));
});

test('queued messages stand in their order, apart from those for an absent computer', async () => {
  agents.known.nodes = [computer('desk', { connected: false })];
  list = {
    items: [
      queued(901, 'right away', { afterTurn: false }),
      queued(902, 'first'),
      queued(903, '', { attachments: [attachmentOf(1)] }),
    ],
  };
  await openSession({ state: 'working' });
  expect(await screen.findByText(several(2))).toBeOnTheScreen();
  expect(screen.getByText('Waits until desk is back, for at most 24 hours')).toBeOnTheScreen();
  expect(button('Take back: right away')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Edit: / })).toBeNull();
  await unfold();
  const names = screen
    .getAllByRole('button', { name: /^Edit: / })
    .map(({ props }) => (props as { 'aria-label': string })['aria-label']);
  expect(names).toEqual(['Edit: first', 'Edit: 1 picture']);
});

test('a queued message can be sent now', async () => {
  list = { items: [queued(901, 'first'), queued(902, 'second')] };
  await openSession();
  hub.answer('post', sendPath, ({ path }) => {
    list = { items: list.items.filter(({ id }) => !path.includes(id)) };
    return { queued: false };
  });
  await unfold();
  fireEvent.press(button('Send now: second'));
  await waitFor(() => expect(screen.queryByText('second')).not.toBeOnTheScreen());
  expect(screen.getByText('first')).toBeOnTheScreen();
  expect(hub.countOf('post', sendPath)).toBe(1);
});

test('sending now says why it did not work', async () => {
  list = { items: [queued(901, 'first')] };
  await openSession();
  hub.fail('post', sendPath, 409, { detail: 'The folder is not allowed there.' });
  fireEvent.press(await screen.findByRole('button', { name: 'Send now: first' }));
  expect(await screen.findByText('Sending now: failed')).toBeOnTheScreen();
  expect(screen.getByText('The folder is not allowed there.')).toBeOnTheScreen();
  expect(screen.getByText('first')).toBeOnTheScreen();
});

test('a removed message can stay as a draft', async () => {
  list = { items: [queued(901, 'first', { attachments: [attachmentOf(1)] })] };
  await openSession();
  hub.answer('delete', messagePath, () => {
    list = { items: [] };
    return undefined;
  });
  fireEvent.press(await screen.findByRole('button', { name: 'Remove: first' }));
  fireEvent.press(await screen.findByRole('button', { name: 'Keep as draft' }));
  await waitFor(async () => expect((await field()).props['value']).toBe('first'));
  expect(await screen.findByRole('button', { name: 'Look at photo-1.jpg' })).toBeOnTheScreen();
  expect(sent()).toHaveLength(0);
});

test.each([
  ['stopped', /because the turn was stopped/],
  ['failed', /because the last turn failed/],
  ['unanswered', /because nobody answered/],
  ['limit', /because the usage limit was reached/],
  ['refused', /because desk refused the next message/],
  ['old', /older than 24 hours/],
  ['editing', /somebody edits the next message/],
  ['outdated', /until you update tsynapse on desk/],
] as const)('a queue that is held says why: %s', async (held, reason) => {
  list = { items: [queued(901, 'first')], held };
  await openSession({ state: 'idle' });
  expect(await screen.findByText(reason)).toBeOnTheScreen();
  expect(screen.queryByText(one)).not.toBeOnTheScreen();
});

test('a queue that is held shows its messages, and can be folded', async () => {
  list = { items: [queued(901, 'first'), queued(902, 'second')], held: 'stopped' };
  await openSession({ state: 'idle' });
  expect(await screen.findByRole('button', { name: 'Send now: first' })).toBeOnTheScreen();
  const head = button(/^Waits, because the turn was stopped/);
  expect(head).toBeExpanded();
  const name = String(head.props['aria-label']);
  fireEvent.press(head);
  await waitFor(() => expect(screen.queryByText('second')).not.toBeOnTheScreen());
  expect(button(name)).toBeCollapsed();
  expect(screen.getByText(/because the turn was stopped/)).toBeOnTheScreen();
});

async function openEditor(name: string) {
  fireEvent.press(await screen.findByRole('button', { name: `Edit: ${name}` }));
  return screen.findByLabelText('Message');
}

test('a queued message is held while it is changed, and keeps its pictures', async () => {
  list = { items: [queued(901, 'first', { attachments: [attachmentOf(9)] })] };
  await openSession();
  const editor = await openEditor('first');
  await waitFor(() => expect(edits()).toEqual([{ revision: 1, editing: true }]));
  await agents.wait(60_000);
  expect(edits()).toHaveLength(2);

  nextPhoto('IMG_1.jpg', { type: 'image/jpeg', width: 1_200, height: 900 });
  const [, addToQueued] = screen.getAllByRole('button', { name: 'Add pictures or files' });
  fireEvent.press(addToQueued as ReturnType<typeof button>);
  fireEvent.press(await screen.findByRole('button', { name: 'Photos' }));
  await screen.findByRole('button', { name: 'Look at IMG_1.jpg' });
  fireEvent.changeText(editor, 'first, but better');
  await agents.wait(1_000);
  fireEvent.press(button('Save'));
  await waitFor(() =>
    expect(edits().at(-1)).toEqual({
      revision: 1,
      text: 'first, but better',
      attachments: [attachmentOf(9).id, attachmentOf(1).id],
    }),
  );
  expect(await screen.findByRole('button', { name: 'Edit: first, but better' })).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByText('Change a queued message')).not.toBeOnTheScreen());
  expect(edits().filter(({ editing }) => editing === false)).toHaveLength(0);
});

test('an edit that is given up lets the message go', async () => {
  list = { items: [queued(901, 'first')] };
  await openSession();
  fireEvent.changeText(await openEditor('first'), 'something else');
  fireEvent.press(button('Cancel'));
  await waitFor(() => expect(edits().at(-1)).toEqual({ revision: 1, editing: false }));
  expect((await openEditor('first')).props['value']).toBe('first');
});

test('a message that went out during the edit leaves the new text in the message field', async () => {
  list = { items: [queued(901, 'first')] };
  await openSession();
  const editor = await openEditor('first');
  fireEvent.changeText(editor, 'first, but better');
  hub.fail('patch', messagePath, 404, { detail: 'no such message waits' });
  list = { items: [] };
  fireEvent.press(button('Save'));
  expect(await screen.findByText('It already went to the agent')).toBeOnTheScreen();
  await waitFor(async () => expect((await field()).props['value']).toBe('first, but better'));
});

test('nothing is typed or added while a change is saved, and after a refusal it goes on', async () => {
  list = { items: [queued(901, 'first')] };
  await openSession();
  const editor = await openEditor('first');
  fireEvent.changeText(editor, 'first, but better');
  const slow = createGate();
  hub.respond('patch', messagePath, async () => {
    await slow.pass();
    return problem(500, { detail: 'not now' });
  });
  nextPhoto('IMG_1.jpg', { type: 'image/jpeg', width: 1_200, height: 900 });
  const addToQueued = () => {
    const [, add] = screen.getAllByRole('button', { name: 'Add pictures or files' });
    fireEvent.press(add as ReturnType<typeof button>);
    return screen.queryByRole('button', { name: 'Photos' });
  };
  fireEvent.press(button('Save'));
  await waitFor(() => expect(editor.props['readOnly']).toBe(true));
  expect(addToQueued()).toBeNull();
  slow.open();
  expect(await screen.findByText(/not now/)).toBeOnTheScreen();
  expect(editor.props['readOnly']).toBe(false);
  expect(editor.props['value']).toBe('first, but better');
});

test('a change on another device is not overwritten without a word', async () => {
  list = { items: [queued(901, 'first')] };
  const session = await openSession();
  const editor = await openEditor('first');
  fireEvent.changeText(editor, 'mine');
  list = { items: [queued(901, 'theirs', { revision: 2 })] };
  announce(session);
  await screen.findByText('theirs');
  hub.respond('patch', messagePath, ({ body }) =>
    (body as EditMessageInputBody).revision === 2
      ? Response.json(queued(901, 'mine', { revision: 3 }))
      : problem(409, { detail: 'The message was changed elsewhere.' }),
  );
  fireEvent.press(button('Save'));
  expect(await screen.findByText(/changed on another device/)).toBeOnTheScreen();
  expect(editor.props['value']).toBe('mine');
  fireEvent.press(button('Save'));
  await waitFor(() =>
    expect(edits().at(-1)).toEqual({ revision: 2, text: 'mine', attachments: [] }),
  );
  await waitFor(() => expect(screen.queryByText('Change a queued message')).not.toBeOnTheScreen());
});

test('an older computer says that it cannot queue, and gets the message now', async () => {
  offer('settings');
  useWhenStore.setState({ wanted: 'after_turn' });
  await openSession();
  hub.answer('post', messagesPath, { queued: false });
  await type('Continue');
  expect(await screen.findByText(/Update tsynapse on desk to queue messages/)).toBeOnTheScreen();
  expect(await choice('Now')).toBeChecked();
  fireEvent.press(button('Send the message'));
  await waitFor(() => expect(sent()).toEqual([{ text: 'Continue' }]));
});

test('an older hub that knows no queue is named, and the text stays', async () => {
  useWhenStore.setState({ wanted: 'after_turn' });
  await openSession();
  hub.fail('post', messagesPath, 422, {
    detail: 'validation failed',
    errors: [{ location: 'body.when', message: 'unexpected property' }],
  });
  await write('Continue');
  expect(await screen.findByText(/The hub needs an update for this/)).toBeOnTheScreen();
  expect((await field()).props['value']).toBe('Continue');
});

test('the next instruction can be queued beside the changes', async () => {
  const session = agents.session();
  await agents.open(`/agents/changes/${session.id}`);
  await hub.connect();
  hub.answer('post', messagesPath, ({ body }) => {
    list = { items: [queued(901, (body as AgentMessageInputBody).text)] };
    return { queued: true };
  });
  await type('Now the tests');
  fireEvent.press(await choice('After this turn'));
  fireEvent.press(button('Send the message'));
  expect(await screen.findByRole('button', { name: 'Edit: Now the tests' })).toBeOnTheScreen();
  expect(sent()).toEqual([{ text: 'Now the tests', when: 'after_turn' }]);
});
