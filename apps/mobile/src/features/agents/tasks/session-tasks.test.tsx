import type { AgentTasks } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { StateRing } from '@tsynapse/ui';

import { installFakeAgents } from '../testing/fake-agents';
import { openDetails } from '../testing/open-details';

const agents = installFakeAgents();
const { hub } = agents;

const tasks: AgentTasks = {
  done: 1,
  total: 3,
  now: 'Fix the cart',
  items: [
    { text: 'Look around', state: 'done' },
    { text: 'Fix the cart', state: 'working' },
    { text: 'Run the tests', state: 'pending' },
  ],
};

const button = (name: string) => screen.findByRole('button', { name });

test('the tasks of an agent are one line that opens to the whole list', async () => {
  const session = agents.session({ tasks });
  await agents.open(`/agents/${session.id}`);
  await openDetails();
  fireEvent.press(await button('Show the tasks. 1 of 3 done. Fix the cart'));
  for (const label of ['Done: Look around', 'Now: Fix the cart', 'Later: Run the tests']) {
    expect(await screen.findByLabelText(label)).toBeOnTheScreen();
  }
  fireEvent.press(await button('Hide the tasks. 1 of 3 done. Fix the cart'));
  await waitFor(() => expect(screen.queryByLabelText('Done: Look around')).not.toBeOnTheScreen());
});

test('a task that is done gets its check in place, and nothing turns after the turn', async () => {
  const session = agents.session({ tasks });
  await agents.open(`/agents/${session.id}`);
  await openDetails();
  fireEvent.press(await button('Show the tasks. 1 of 3 done. Fix the cart'));
  await hub.connect();
  const ring = screen
    .UNSAFE_getAllByType(StateRing)
    .find(({ props }) => props.state === 'working' && props.rests === false);
  const items = tasks.items?.map((task) => ({ ...task, state: 'done' as const })) ?? [];
  agents.change(session, { state: 'idle', tasks: { done: 3, total: 3, items } });
  hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
  expect(await screen.findByLabelText('Done: Fix the cart')).toBeOnTheScreen();
  expect(ring?.props).toMatchObject({ state: 'done', rests: true });
  await button('Hide the tasks. 3 of 3 done');
});

test('nothing turns while the agent waits for the end of a usage limit', async () => {
  const session = agents.session({ tasks, continues: 'limit' });
  await agents.open(`/agents/${session.id}`);
  await openDetails();
  fireEvent.press(await button('Show the tasks. 1 of 3 done. Fix the cart'));
  await screen.findByLabelText('Now: Fix the cart');
  const rings = screen.UNSAFE_getAllByType(StateRing).map(({ props }) => props);
  expect(rings.filter(({ state }) => state === 'working')).toEqual([
    expect.objectContaining({ rests: true }),
  ]);
});

test('the line follows the agent and leaves with the list', async () => {
  const session = agents.session({ tasks });
  await agents.open(`/agents/${session.id}`);
  await openDetails();
  await button('Show the tasks. 1 of 3 done. Fix the cart');
  await hub.connect();
  const announce = () =>
    hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
  agents.change(session, { tasks: { ...tasks, done: 3, now: undefined } });
  announce();
  await button('Show the tasks. 3 of 3 done');
  agents.change(session, { tasks: undefined });
  announce();
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: /the tasks/ })).not.toBeOnTheScreen(),
  );
});

test('the list of agents says how far each one is', async () => {
  agents.session({ title: 'Repair the shop', state: 'working', tasks: { done: 1, total: 3 } });
  agents.session({ title: 'Without a list', state: 'working' });
  await agents.open('/agents');
  expect(
    await screen.findByRole('button', { name: /^Repair the shop, Working, 1 of 3 done, desk/ }),
  ).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: /^Without a list, Working, desk/ })).toBeOnTheScreen();
});
