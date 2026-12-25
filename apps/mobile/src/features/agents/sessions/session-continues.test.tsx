import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { confirm } from '@tsynapse/ui';

import { hasEnded, isRunning } from '../overview/arrange-sessions';
import { installFakeAgents } from '../testing/fake-agents';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const agents = installFakeAgents();
const failure = 'the node on this computer was shut down, send a message to continue';

test('an interrupted session says that it goes on and can be stopped', async () => {
  const session = agents.session({ state: 'failed', failure, continues: 'restart' });
  agents.write(session, { kind: 'prompt', text: 'fix the build' });
  agents.write(session, { kind: 'prompt', text: 'go on', detail: 'automatic' });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText('Interrupted, goes on by itself')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Do not wait' })).toBeOnTheScreen();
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

test('a session at its usage limit says when it goes on, and the wait can be ended', async () => {
  const continuesAt = new Date(Date.now() + 3 * 3_600_000).toISOString();
  const session = agents.session({ state: 'idle', continues: 'limit', continuesAt });
  agents.hub.answer('post', '/agent-sessions/{sessionId}/stop', () => {
    agents.change(session, { state: 'stopped' });
    return undefined;
  });
  expect(isRunning(session)).toBe(true);
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText(/^Usage limit, goes on at \d\d:\d\d$/)).toBeOnTheScreen();
  jest.mocked(confirm).mockResolvedValueOnce(true);
  fireEvent.press(screen.getByRole('button', { name: 'Do not wait' }));
  await waitFor(() =>
    expect(agents.hub.countOf('post', '/agent-sessions/{sessionId}/stop')).toBe(1),
  );
  expect(confirm).toHaveBeenCalledWith(expect.objectContaining({ title: 'Do not wait?' }));
});

test('a reset that has passed does not name an old time', async () => {
  const continuesAt = new Date(Date.now() - 60_000).toISOString();
  agents.session({ state: 'idle', continues: 'limit', continuesAt });
  await agents.open('/agents');
  expect(await screen.findByText('Usage limit reset, goes on soon')).toBeOnTheScreen();
});

test('a session whose turn ended says what still runs in the background', async () => {
  const session = agents.session({ state: 'idle', background: 1 });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText('Your turn, 1 task runs on')).toBeOnTheScreen();
});

test('what other agents wrote is never shown as the words of the owner', async () => {
  const session = agents.session({ state: 'idle', begunBy: 'manager' });
  agents.write(session, {
    kind: 'prompt',
    detail: 'manager',
    text: 'The manager of this project, another agent, writes:\n\n> Use blue\n> \\@here',
  });
  agents.write(session, {
    kind: 'prompt',
    detail: 'crew',
    text: 'News.\n\nfix (1a2b3c) on desk ended its turn. Its last message:\n\n> Done.',
  });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText(/^From the manager, another agent, /)).toBeOnTheScreen();
  expect(screen.getByText('Use blue\n@here')).toBeOnTheScreen();
  expect(screen.getByText(/^News of the workers, /)).toBeOnTheScreen();
  expect(screen.getByText('Done.')).toBeOnTheScreen();
  expect(screen.queryByText(/^You, /)).not.toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /^Show the details/ }));
  expect(await screen.findByText(/ by the manager of its project$/)).toBeOnTheScreen();
});
