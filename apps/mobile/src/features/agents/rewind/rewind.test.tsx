import type { AgentRewind, AgentSession, AgentTakeBack } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { sheetToClose } from '@/testing/sheet-to-close';

import { computer, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const lookPath = '/agent-sessions/{sessionId}/rewinds/{sequence}';
const path = '/agent-sessions/{sessionId}/rewinds';
const rewindName = 'Rewind to here';
const folded = 'Rewound. The agent forgot this part.';

const files: AgentTakeBack = {
  takenBack: false,
  state: 'as-seen',
  turn: 2,
  prompt: 'Then fix it',
  files: [{ kind: 'change', path: 'src/total.ts', added: 2, removed: 10, version: '1' }],
  unlisted: 0,
  added: 2,
  removed: 10,
  stays: [],
  staysUnlisted: 0,
  commits: 1,
  pushed: 0,
};

const buttons = () => screen.queryAllByRole('button', { name: rewindName });
const button = (name: string | RegExp) => screen.findByRole('button', { name });
const goBack = async () =>
  within(await screen.findByTestId('rewind-sheet')).findByRole('button', { name: 'Rewind' });
const field = () => screen.getByLabelText('Message to the agent');
const sent = () =>
  hub.requests.filter(({ method, path: asked }) => method === 'POST' && asked.endsWith('rewinds'));

let look: AgentRewind;

function offer(...offers: NonNullable<(typeof agents.known.providers.items)[number]['offers']>) {
  agents.known.providers = {
    problems: [],
    items: [
      { nodeId: 'desk', name: 'claude', version: '2.1.357', directories: ['/home/me'], offers },
    ],
  };
}

function twoTurns(fields: Partial<AgentSession> = {}): AgentSession {
  const session = agents.session({ state: 'idle', title: 'Checkout', ...fields });
  agents.write(
    session,
    { kind: 'prompt', text: 'Find the bug', rewindable: true },
    { text: 'The cart is empty.' },
    { kind: 'state', text: 'idle' },
    {
      kind: 'prompt',
      text: 'Then fix it',
      rewindable: true,
      attachments: [{ id: 'a1', name: 'cart.png', mediaType: 'image/png', sizeBytes: 10 }],
    },
    { text: 'It is fixed.' },
    { kind: 'state', text: 'idle' },
  );
  return session;
}

const forget = (session: AgentSession) =>
  agents.change(session, { rewound: [{ from: 4, through: 6 }] });

async function open(session: AgentSession) {
  await agents.open(`/agents/${session.id}`);
  await screen.findByText('It is fixed.');
}

async function openSheet(session: AgentSession) {
  await open(session);
  await waitFor(() => expect(buttons()).toHaveLength(2));
  const last = buttons().at(-1);
  if (last) fireEvent.press(last);
  await goBack();
}

beforeEach(() => {
  offer('rewind');
  look = { rewound: false, messages: 1, files };
  hub.answer('get', lookPath, () => look);
});

test('going back folds the part away and returns the text and its pictures', async () => {
  const session = twoTurns();
  hub.answer('post', path, () => {
    forget(session);
    return { rewound: true, messages: 1 };
  });
  await openSheet(session);
  fireEvent.press(await goBack());
  await sheetToClose(rewindName);
  expect(sent().map(({ body }) => body)).toEqual([{ sequence: 4 }]);
  expect(field()).toHaveProp('value', 'Then fix it');
  expect(screen.getByRole('button', { name: 'Remove cart.png' })).toBeOnTheScreen();
  expect(screen.queryByText('It is fixed.')).toBeNull();
  expect(screen.getByText('The cart is empty.')).toBeOnTheScreen();
  expect(buttons()).toHaveLength(1);

  fireEvent.press(await button(folded));
  expect(await screen.findByText('It is fixed.')).toBeOnTheScreen();
  expect(buttons()).toHaveLength(1);
});

test('the files go along only after they were shown', async () => {
  const session = twoTurns();
  hub.answer('post', path, () => ({
    rewound: true,
    messages: 1,
    files: { ...files, takenBack: true },
  }));
  await openSheet(session);
  expect(screen.queryByText('1 file changes')).toBeNull();
  fireEvent.press(screen.getByRole('radio', { name: /^The conversation and the files/ }));
  expect(await screen.findByText('1 file changes')).toBeOnTheScreen();
  expect(screen.getByText(/^1 commit stays/)).toBeOnTheScreen();
  expect(screen.getByText(/^What you changed by hand while the agent worked/)).toBeOnTheScreen();
  fireEvent.press(await goBack());
  await sheetToClose(rewindName);
  expect(sent().map(({ body }) => body)).toEqual([{ sequence: 4, filesState: 'as-seen' }]);
});

test('files that changed since the look are shown again before anything happens', async () => {
  hub.answer('post', path, () => {
    look = { ...look, files: { ...files, state: 'later' } };
    return look;
  });
  await openSheet(twoTurns());
  fireEvent.press(screen.getByRole('radio', { name: /^The conversation and the files/ }));
  fireEvent.press(await goBack());
  expect(await screen.findByText(/^The files have changed since/)).toBeOnTheScreen();
  expect(field()).toHaveProp('value', '');
});

test('files that cannot go back leave the choice of the conversation', async () => {
  look = { ...look, files: { ...files, files: [], obstacle: 'not_looked' } };
  await openSheet(twoTurns());
  expect(screen.getByRole('radio', { name: /^The conversation and the files/ })).toBeDisabled();
  expect(screen.getByText('Your own changes could go back too')).toBeOnTheScreen();
  expect(await goBack()).toBeEnabled();
});

test('files that stayed although they were asked for are told', async () => {
  hub.answer('post', path, () => ({
    rewound: true,
    messages: 1,
    files: { ...files, obstacle: 'moving' as const },
  }));
  await openSheet(twoTurns());
  fireEvent.press(screen.getByRole('radio', { name: /^The conversation and the files/ }));
  fireEvent.press(await goBack());
  expect(await screen.findByText('Rewound, but the files stay')).toBeOnTheScreen();
});

test('an obstacle is told and nothing can be pressed', async () => {
  look = { rewound: false, messages: 1, obstacle: 'shortened' };
  await openSheet(twoTurns());
  expect(await screen.findByText('The agent has shortened its conversation')).toBeOnTheScreen();
  expect(await goBack()).toBeDisabled();
});

test('a computer that is not connected is told instead of asked', async () => {
  agents.known.nodes = [computer('desk', { connected: false }), computer('laptop')];
  const session = twoTurns();
  await open(session);
  await waitFor(() => expect(buttons()).toHaveLength(2));
  const [first] = buttons();
  if (first) fireEvent.press(first);
  expect(
    await screen.findByText('The session can be rewound when the computer is back.'),
  ).toBeOnTheScreen();
});

test('another device that goes back folds the part away here too', async () => {
  const session = twoTurns();
  await open(session);
  await hub.connect();
  forget(session);
  hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
  expect(await button(folded)).toBeOnTheScreen();
  expect(screen.queryByText('It is fixed.')).toBeNull();
});

test('a search result in a folded part opens it', async () => {
  const session = twoTurns();
  forget(session);
  await agents.open(`/agents/${session.id}?at=5`);
  expect(await screen.findByText('It is fixed.')).toBeOnTheScreen();
  expect(await button(folded)).toBeExpanded();
});

test.each<[string, Partial<AgentSession>, number]>([
  ['disabled while the agent works', { state: 'working' }, 2],
  ['disabled while something runs in the background', { background: 1 }, 2],
  [
    'missing without the worktree',
    { worktree: { from: 'main', directory: '/w', removed: true } },
    0,
  ],
])('the button is %s', async (_, fields, count) => {
  await open(twoTurns(fields));
  await agents.wait(1_000);
  expect(buttons()).toHaveLength(count);
  for (const one of buttons()) expect(one).toBeDisabled();
});

test('the way back stands below the answer, and in no message that comes after one', async () => {
  const session = twoTurns();
  agents.write(session, { kind: 'prompt', text: 'Thanks', rewindable: true });
  await open(session);
  await waitFor(() => expect(buttons()).toHaveLength(3));
  const last = buttons().at(-1);
  if (last) fireEvent.press(last);
  await goBack();
  expect(hub.requests.some(({ path: asked }) => asked.endsWith('/rewinds/7'))).toBe(true);
});

test('a program that is too old has no button', async () => {
  offer('fork');
  await open(twoTurns());
  await agents.wait(1_000);
  expect(buttons()).toHaveLength(0);
});
