import { screen } from '@testing-library/react-native';

import { hasEnded, isRunning } from '../overview/arrange-sessions';
import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const failure = 'the node on this computer was shut down, send a message to continue';

test('an interrupted session says that it goes on and can be stopped', async () => {
  const session = agents.session({ state: 'failed', failure, continues: 'restart' });
  agents.write(session, { kind: 'prompt', text: 'fix the build' });
  agents.write(session, { kind: 'prompt', text: 'go on', detail: 'automatic' });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText('Interrupted, goes on by itself')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Stop the agent' })).toBeOnTheScreen();
  expect(await screen.findByText(/^Sent by the hub, /)).toBeOnTheScreen();
  expect(screen.getByText(/^You, /)).toBeOnTheScreen();
});

test('an interrupted session is listed with those that work, without an error', async () => {
  const session = agents.session({ state: 'failed', failure, continues: 'restart' });
  expect(isRunning(session)).toBe(true);
  expect(hasEnded(session)).toBe(false);
  await agents.open('/agents');
  expect(await screen.findByText('Interrupted, goes on by itself')).toBeOnTheScreen();
  expect(screen.queryByText(failure)).toBeNull();
});
