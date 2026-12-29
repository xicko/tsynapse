import type { AgentSession, OwnerQuestion } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { phone, resetPhone } from '@/testing/fake-phone';

import { installFakeAgents } from '../testing/fake-agents';

import { allowCommand } from './allow-command';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const agents = installFakeAgents();

beforeEach(resetPhone);
const { hub } = agents;

const about = 'Claude Code in the folder app will run every command.';
const key = { state: 'there', publicKey: 'a2V5', code: 'e404 bcda b955 e94e aff3' } as const;

const button = (name: string | RegExp) => screen.findByRole('button', { name });
const sent = (path: string) => hub.requests.filter((request) => request.path.endsWith(path));

function statementFor(subject: string, words = about): OwnerQuestion {
  return {
    statement: {
      action: 'agent.without-checks',
      subject,
      about: words,
      computer: 'desk',
      computerName: 'desk',
      number: 'AQ==',
      until: 1,
    },
  };
}

function begin(fields: Partial<AgentSession> = {}) {
  agents.known.providers = {
    items: [
      { nodeId: 'desk', name: 'claude', version: '2', directories: ['/a'], offers: ['settings'] },
    ],
    problems: [],
  };
  const session = agents.session({ state: 'idle', begunPolicy: 'ask', ...fields });
  const change = (changed: Partial<AgentSession>) => {
    agents.change(session, changed);
    return { ...session, ...changed };
  };
  hub.answer('post', '/agent-sessions/{sessionId}/without-checks/question', () =>
    statementFor(session.id),
  );
  hub.answer('post', '/agent-sessions/{sessionId}/without-checks', () =>
    change({ withoutChecks: { since: '2026-01-01T00:00:00Z' } }),
  );
  hub.answer('delete', '/agent-sessions/{sessionId}/without-checks', () =>
    change({ withoutChecks: undefined }),
  );
  return session;
}

async function openSession({ id }: AgentSession) {
  await agents.open(`/agents/${id}`);
  await screen.findByLabelText('Message to the agent');
}

async function openSheet(session: AgentSession) {
  await openSession(session);
  fireEvent.press(await button(/^Change this session/));
  fireEvent.press(await button('Allow everything…'));
}

async function allow() {
  await waitFor(() =>
    expect(screen.getByRole('button', { name: 'Allow everything' })).toBeEnabled(),
  );
  fireEvent.press(screen.getByRole('button', { name: 'Allow everything' }));
}

test('a fingerprint allows everything, and one press ends it', async () => {
  phone.ownerKey = key;
  await openSheet(begin());
  expect(await screen.findByText(about)).toBeOnTheScreen();
  await allow();
  expect(await screen.findByText('Everything is allowed')).toBeOnTheScreen();
  expect(await screen.findByText('Everything allowed · Default model')).toBeOnTheScreen();
  expect(phone.signed.map((signed) => signed.about)).toEqual([about]);
  expect(sent('/without-checks').map(({ body }) => body)).toEqual([{ signature: 'c2lnbmVk' }]);
  fireEvent.press(await button('Ask me again'));
  await waitFor(() => expect(screen.queryByText('Everything is allowed')).not.toBeOnTheScreen());
  expect(await screen.findByText('Default model · asks first')).toBeOnTheScreen();
});

test('without a finger nothing is sent', async () => {
  phone.ownerKey = key;
  phone.fingerprint = 'blocked';
  await openSheet(begin());
  await allow();
  expect(await screen.findByText(/^The fingerprint reader is locked/)).toBeOnTheScreen();
  expect(sent('/without-checks')).toEqual([]);
});

test('a statement about something else is not signed', async () => {
  phone.ownerKey = key;
  const session = begin();
  hub.answer('post', '/agent-sessions/{sessionId}/without-checks/question', statementFor('other'));
  await openSheet(session);
  await allow();
  expect(await screen.findByText(/^The computer asked for something else/)).toBeOnTheScreen();
  expect(phone.signed).toEqual([]);
});

test('words that changed after the page showed them are not signed', async () => {
  phone.ownerKey = key;
  const session = begin();
  await openSheet(session);
  expect(await screen.findByText(about)).toBeOnTheScreen();
  hub.answer(
    'post',
    '/agent-sessions/{sessionId}/without-checks/question',
    statementFor(session.id, 'Another agent will run every command.'),
  );
  await allow();
  expect(await screen.findByText(/^The computer asked for something else/)).toBeOnTheScreen();
  expect(phone.signed).toEqual([]);
});

test('a new phone makes a key and shows the command for the computer', async () => {
  phone.ownerKey = { state: 'missing', publicKey: null, code: null };
  const session = begin();
  hub.answer('post', '/agent-sessions/{sessionId}/without-checks/question', {
    program: '/opt/bin/tsyn',
  });
  await openSheet(session);
  fireEvent.press(await button('Create the key'));
  expect(await screen.findByText("sudo '/opt/bin/tsyn' owner-key --allow a2V5")).toBeOnTheScreen();
  expect(screen.getByText(key.code)).toBeOnTheScreen();
  hub.answer('post', '/agent-sessions/{sessionId}/without-checks/question', () =>
    statementFor(session.id),
  );
  fireEvent.press(await button('I ran it'));
  expect(await screen.findByText(about)).toBeOnTheScreen();
});

test.each<[string, Partial<AgentSession>]>([
  ['that only reads', { approvalPolicy: 'read_only' }],
  ['whose plan waits', { planning: true }],
  ['that may do everything already', { withoutChecks: { since: '2026-01-01T00:00:00Z' } }],
])('a session %s has no offer', async (_, fields) => {
  phone.ownerKey = key;
  await openSession(begin(fields));
  fireEvent.press(await button(/^Change this session/));
  await button('Change');
  expect(screen.queryByRole('button', { name: 'Allow everything…' })).toBeNull();
});

test('a path with a quote stays one word of the command', () => {
  expect(allowCommand("/Users/o'neil/tsyn", 'a2V5')).toBe(
    `sudo '/Users/o'\\''neil/tsyn' owner-key --allow a2V5`,
  );
});
