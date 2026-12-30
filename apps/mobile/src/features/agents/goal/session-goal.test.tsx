import type { AgentSession } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '../testing/fake-agents';
import { openDetails } from '../testing/open-details';

const agents = installFakeAgents();
const { hub } = agents;

const goal: AgentSession['goal'] = { text: 'All tests pass', state: 'active' };
const button = (name: string) => screen.findByRole('button', { name });

test('the goal stands at the top until the agent reached it and works on', async () => {
  const session = agents.session({ state: 'working', goal });
  await agents.open(`/agents/${session.id}`);
  await openDetails();
  fireEvent.press(await button('Show the goal. Goal: All tests pass'));
  await button('Hide the goal. Goal: All tests pass');
  await hub.connect();
  const announce = () =>
    hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
  agents.change(session, {
    state: 'idle',
    goal: { ...goal, state: 'reached', reason: 'They all pass' },
  });
  announce();
  await button('Hide the goal. Goal reached: All tests pass');
  expect(await screen.findByText('Last check: They all pass')).toBeOnTheScreen();
  agents.change(session, { state: 'working', goal: undefined });
  announce();
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: /the goal/ })).not.toBeOnTheScreen(),
  );
});

test('the owner removes a goal, which happens at the end of the turn', async () => {
  const session = agents.session({ state: 'working', goal });
  hub.answer('delete', '/agent-sessions/{sessionId}/goal', () => undefined);
  await agents.open(`/agents/${session.id}`);
  await openDetails();
  fireEvent.press(await button('Remove the goal'));
  expect(await button('The goal is removed at the end of this turn')).toBeDisabled();
  expect(hub.requests.filter(({ method }) => method.toLowerCase() === 'delete')).toHaveLength(1);
});

test('at rest it says how the agent continues with it', async () => {
  const session = agents.session({ state: 'idle', goal: { ...goal, state: 'paused' } });
  await agents.open(`/agents/${session.id}`);
  await openDetails();
  fireEvent.press(await button('Show the goal. Goal paused: All tests pass'));
  expect(await screen.findByText('Send /goal resume to continue.')).toBeOnTheScreen();
});
