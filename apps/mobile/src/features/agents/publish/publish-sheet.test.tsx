import type { AgentFolderChanges, AgentMessageInputBody, AgentSession } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { json, problem } from '@/testing/fake-hub';

import { installFakeAgents, noChanges } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const messagesPath = '/agent-sessions/{sessionId}/messages';
const changes: AgentFolderChanges = {
  ...noChanges,
  files: [{ kind: 'change', path: 'src/cart.ts', added: 2, removed: 1, version: '1' }],
  added: 2,
  removed: 1,
};

const button = (name: string | RegExp) => screen.findByRole('button', { name });
const sent = () =>
  hub.requests
    .filter(({ method, path }) => method === 'POST' && path.endsWith('/messages'))
    .map(({ body }) => body as AgentMessageInputBody);

function offerQueue() {
  agents.known.providers = {
    items: [
      {
        nodeId: 'desk',
        name: 'claude',
        version: '2.1.0',
        directories: ['/home'],
        offers: ['queue'],
      },
    ],
    problems: [],
  };
}

async function openChanges(fields: Partial<AgentSession>) {
  hub.answer('get', '/agent-sessions/{sessionId}/changes', changes);
  hub.answer('post', messagesPath, { queued: false });
  const session = agents.session(fields);
  await agents.open(`/agents/changes/${session.id}`);
  await button('Open the session');
  return session;
}

async function openSheet(fields: Partial<AgentSession>) {
  const session = await openChanges(fields);
  fireEvent.press(await button('Open a pull request…'));
  await button('Ask the agent');
  return session;
}

test('an agent that rests is asked at once, with the wish of the owner', async () => {
  await openSheet({ state: 'idle' });
  expect(screen.getByRole('radio', { name: /^Commit, push and open/ })).toBeChecked();
  fireEvent.changeText(screen.getByLabelText('Anything else (optional)'), 'Open it as a draft.');
  fireEvent.press(await button('Ask the agent'));
  await waitFor(() => expect(sent()).toHaveLength(1));
  expect(sent()[0]?.text).toMatch(/open a pull request\.[^]*Also:\nOpen it as a draft\.$/);
  expect(sent()[0]).not.toHaveProperty('when');
  expect(await screen.findByText('Claude Code was asked')).toBeOnTheScreen();
});

test('an agent that works is asked after its turn', async () => {
  offerQueue();
  await openSheet({ state: 'working' });
  fireEvent.press(screen.getByRole('radio', { name: /^Commit and push/ }));
  fireEvent.press(await button('Ask the agent'));
  await waitFor(() => expect(sent()).toHaveLength(1));
  expect(sent()[0]).toMatchObject({ when: 'after_turn' });
  expect(sent()[0]?.text).toContain('Open no new pull request.');
});

test('a request that was not confirmed goes again under the same key', async () => {
  await openSheet({ state: 'stopped' });
  const keys: (string | null)[] = [];
  let isAway = true;
  hub.respond('post', messagesPath, ({ headers }) => {
    keys.push(headers.get('Idempotency-Key'));
    return isAway ? problem(503) : json(202, { queued: false });
  });
  fireEvent.changeText(screen.getByLabelText('Anything else (optional)'), 'As a draft.');
  fireEvent.press(await button('Ask the agent'));
  await screen.findByRole('alert');
  expect(screen.getByLabelText('Anything else (optional)')).toHaveDisplayValue('As a draft.');
  isAway = false;
  fireEvent.press(await button('Ask the agent'));
  await screen.findByText('Claude Code was asked');
  expect(keys).toEqual([expect.any(String), keys[0]]);
});

test.each([
  ['may only read', { approvalPolicy: 'read_only' }],
  ['runs as one that may only read', { approvalPolicy: 'auto', runningPolicy: 'read_only' }],
  [
    'has no worktree any more',
    { worktree: { directory: '/w', branch: 'agent-x', from: 'main', removed: true } },
  ],
] as const)('is not offered to a session that %s', async (_, fields) => {
  await openChanges({ state: 'idle', ...(fields as Partial<AgentSession>) });
  expect(screen.queryByRole('button', { name: 'Open a pull request…' })).toBeNull();
});
