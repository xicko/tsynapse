import type { AgentSession } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const answer = '/agent-sessions/{sessionId}/overload';

const models = [
  { id: 'opus', name: 'Opus', efforts: ['low'], cost: 3 },
  { id: 'sonnet', name: 'Sonnet', efforts: ['low'], cost: 2 },
];

async function open(more: Partial<AgentSession>) {
  const session = agents.session(more);
  const { nodeId } = session;
  hub.answer('get', '/nodes', { items: [computer(nodeId)] });
  hub.answer('get', '/agent-providers', {
    items: [
      {
        nodeId,
        name: session.provider,
        version: '2',
        directories: [],
        offers: ['settings'],
        models,
      },
    ],
    problems: [],
  });
  await agents.open(`/agents/${session.id}`);
  return session;
}

const sent = (method: string) =>
  hub.requests.filter((request) => request.method === method).at(-1)?.body;

function becomes(session: AgentSession, fields: Partial<AgentSession>) {
  return () => {
    agents.change(session, fields);
    return { ...session, ...fields };
  };
}

const button = (name: string) => screen.getByRole('button', { name });

test('the owner is asked, and a yes goes to the hub with the model', async () => {
  const session = await open({ state: 'failed', overload: { model: 'claude-opus-5-6' } });
  hub.answer(
    'post',
    answer,
    becomes(session, {
      state: 'working',
      model: 'sonnet',
      switchedFrom: 'claude-opus-5-6',
      overload: undefined,
    }),
  );
  expect(await screen.findByText('Opus 5.6 is overloaded')).toBeOnTheScreen();
  expect(
    await screen.findByText('The agent stopped. Sonnet costs less than Opus 5.6.'),
  ).toBeOnTheScreen();
  expect(button('Try again')).toBeEnabled();
  expect(button('Wait')).toBeEnabled();
  expect(hub.countOf('post', answer)).toBe(0);
  fireEvent.press(button('Continue with Sonnet'));
  await waitFor(() => expect(sent('POST')).toEqual({ answer: 'switch', model: 'sonnet' }));
  expect(
    await screen.findByRole('button', { name: 'Sonnet instead of Opus 5.6' }),
  ).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByText('Opus 5.6 is overloaded')).not.toBeOnTheScreen());
});

test('an agent that still tries says so, and waiting asks no more', async () => {
  const session = await open({ state: 'working', overload: { model: 'opus', tries: true } });
  hub.answer('post', answer, becomes(session, { overload: undefined }));
  expect(await screen.findByText(/^The agent keeps trying by itself\./)).toBeOnTheScreen();
  fireEvent.press(button('Wait'));
  await waitFor(() => expect(sent('POST')).toEqual({ answer: 'wait' }));
  await waitFor(() => expect(screen.queryByText('Opus is overloaded')).not.toBeOnTheScreen());
});

test('the way back sets the former model', async () => {
  const change = '/agent-sessions/{sessionId}/settings';
  const session = await open({ model: 'sonnet', switchedFrom: 'opus' });
  hub.answer('patch', change, becomes(session, { model: 'opus', switchedFrom: undefined }));
  fireEvent.press(await screen.findByRole('button', { name: 'Sonnet instead of Opus' }));
  fireEvent.press(await screen.findByRole('button', { name: 'Back to Opus' }));
  await waitFor(() => expect(sent('PATCH')).toEqual({ model: 'opus' }));
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: 'Sonnet instead of Opus' })).not.toBeOnTheScreen(),
  );
});
