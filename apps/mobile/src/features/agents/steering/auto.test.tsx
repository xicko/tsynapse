import type { AgentSession, ChangeAgentSettingsInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { insteadOfAuto, insteadOfAutoInShort } from '../names';
import { installFakeAgents } from '../testing/fake-agents';

import { goesBeyond } from './settings';

const agents = installFakeAgents();
const { hub } = agents;

const button = (name: string | RegExp) => screen.findByRole('button', { name });
const choice = (name: string | RegExp) => screen.findByRole('radio', { name });

function offer(offers: readonly string[]) {
  agents.known.providers = {
    items: [
      {
        nodeId: 'desk',
        name: 'claude',
        version: '2.3.0',
        directories: ['/a'],
        offers: [...offers],
      },
    ],
    problems: [],
  };
}

function begin(fields: Partial<AgentSession>) {
  const session = agents.session({ state: 'idle', begunPolicy: 'ask', ...fields });
  hub.answer('patch', '/agent-sessions/{sessionId}/settings', ({ body }) => {
    agents.change(session, body as ChangeAgentSettingsInputBody);
    return agents.known.sessions.find(({ id }) => id === session.id) ?? session;
  });
  return session;
}

const show = async ({ id }: AgentSession) => {
  await agents.open(`/agents/${id}`);
  await screen.findByLabelText('Message to the agent');
};

test('Auto is asked for once more in a session that began with less', async () => {
  offer(['settings', 'auto']);
  await show(begin({}));
  fireEvent.press(await button(/^Change this session/));
  fireEvent.press(await choice(/^Auto, with a safety check/));
  expect(screen.queryByText(/^Update tsynapse and/)).toBeNull();
  fireEvent.press(await button('Change'));
  expect(await screen.findByText('Auto, with a safety check?')).toBeOnTheScreen();
  fireEvent.press(await button('Allow it'));
  expect(await screen.findByText('Default model · auto')).toBeOnTheScreen();
  expect(hub.requests.filter(({ method }) => method === 'PATCH').map(({ body }) => body)).toEqual([
    { approvalPolicy: 'auto' },
  ]);
  expect(goesBeyond('auto', 'edit')).toBe(true);
  expect(goesBeyond('edit', 'auto')).toBe(false);
});

test('a computer without Auto says what to update', async () => {
  offer(['settings']);
  await show(begin({}));
  fireEvent.press(await button(/^Change this session/));
  fireEvent.press(await choice(/^Auto, with a safety check/));
  expect(
    screen.getByText('Update tsynapse and Claude Code on this computer for this.'),
  ).toBeOnTheScreen();
});

test('a session that cannot run in Auto says what it does and why, until it can', async () => {
  offer(['settings', 'auto']);
  const fields = { begunPolicy: 'auto', approvalPolicy: 'auto' } as const;
  const session = begin({ ...fields, runningPolicy: 'ask', withoutAuto: 'model' });
  await show(session);
  const why = 'Asks, because this model has no Auto';
  expect(await screen.findByText('Asks: this model has no Auto · Default model')).toBeOnTheScreen();
  fireEvent.press(await button(/^Show the details/));
  expect(await screen.findByText(why)).toBeOnTheScreen();
  fireEvent.press(await button(/^Change this session/));
  expect(await screen.findByText(`${why}.`)).toBeOnTheScreen();

  await hub.connect();
  const { runningPolicy: _policy, withoutAuto: _reason, ...inAuto } = session;
  agents.known.sessions = [inAuto];
  hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
  await waitFor(() => expect(screen.queryByText(`${why}.`)).not.toBeOnTheScreen());
  expect(await screen.findByText('Default model · auto')).toBeOnTheScreen();
});

test.each([
  [
    'program',
    'ask',
    'Asks, because Codex on this computer needs an update for Auto',
    'Asks: Codex needs an update',
  ],
  [
    'computer',
    'ask',
    'Asks, because tsynapse on this computer needs an update for Auto',
    'Asks: tsynapse needs an update',
  ],
  [
    'steps',
    'edit',
    'Asks outside of its folder, because this computer protects dangerous steps',
    'Changes files: dangerous steps are protected',
  ],
  [
    'refused',
    'edit',
    'Asks outside of its folder, because Codex offers no Auto here',
    'Changes files: no Auto here',
  ],
] as const)(
  'the reason %s with %s is said in words',
  (withoutAuto, runningPolicy, words, short) => {
    const session = {
      provider: 'codex',
      approvalPolicy: 'auto',
      runningPolicy,
      withoutAuto,
    } as const;
    expect(insteadOfAuto(session)).toBe(words);
    expect(insteadOfAutoInShort(session)).toBe(short);
  },
);

test('what Auto stopped is a line of the session, and offers nothing to press', async () => {
  offer(['settings', 'auto']);
  const session = begin({ begunPolicy: 'auto', approvalPolicy: 'auto' });
  agents.write(
    session,
    { kind: 'state', text: 'working' },
    { kind: 'state', text: 'working', detail: 'stopped by Claude Code: it cannot be undone' },
  );
  await show(session);
  expect(await screen.findByText(/stopped by Claude Code: it cannot be undone/i)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /allow/i })).toBeNull();
});
