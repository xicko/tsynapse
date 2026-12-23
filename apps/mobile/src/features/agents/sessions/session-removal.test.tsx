import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { confirm } from '@tsynapse/ui';

import { installFakeAgents } from '../testing/fake-agents';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const sure = jest.mocked(confirm);
const agents = installFakeAgents();
const { hub } = agents;
const sessionPath = '/agent-sessions/{sessionId}';

const asked = (method: string) => hub.requests.filter((request) => request.method === method);

async function openDetails(id: string) {
  await agents.open(`/agents/${id}`);
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
}

test('a session is deleted from its details after a question', async () => {
  const session = agents.session({ state: 'idle', title: 'Old secrets', kept: false });
  hub.answer('delete', sessionPath, ({ path }) => {
    agents.known.sessions = agents.known.sessions.filter(({ id }) => !path.endsWith(id));
    return undefined;
  });
  await openDetails(session.id);
  sure.mockResolvedValueOnce(false);
  fireEvent.press(screen.getByRole('button', { name: 'Delete' }));
  await waitFor(() => expect(sure).toHaveBeenCalledTimes(1));
  expect(asked('DELETE')).toHaveLength(0);
  sure.mockResolvedValueOnce(true);
  fireEvent.press(screen.getByRole('button', { name: 'Delete' }));
  await waitFor(() => expect(asked('DELETE')).toHaveLength(1));
  expect(await screen.findByText('No agents yet')).toBeOnTheScreen();
  expect(screen.queryByText('Old secrets')).toBeNull();
});

test('a session that works has to be stopped before', async () => {
  const session = agents.session({ state: 'working', kept: false });
  await openDetails(session.id);
  expect(screen.getByRole('button', { name: 'Delete' })).toBeDisabled();
  expect(screen.getByText('Stop the agent first to delete the session.')).toBeOnTheScreen();
});

test('a session can be kept', async () => {
  const session = agents.session({ state: 'idle', kept: false });
  hub.answer('patch', sessionPath, ({ body }) => {
    agents.change(session, body as { kept: boolean });
    return agents.known.sessions.find(({ id }) => id === session.id) ?? session;
  });
  await openDetails(session.id);
  fireEvent.press(screen.getByRole('switch', { name: 'Keep for ever' }));
  await waitFor(() => expect(screen.getByRole('switch', { name: 'Keep for ever' })).toBeChecked());
  expect(asked('PATCH').map(({ body }) => body)).toEqual([{ kept: true }]);
});

test('an older hub offers neither of them', async () => {
  const session = agents.session({ state: 'idle' });
  await openDetails(session.id);
  expect(screen.queryByRole('switch', { name: 'Keep for ever' })).toBeNull();
  expect(screen.queryByRole('button', { name: 'Delete' })).toBeNull();
});

test('a session whose output was removed says so and asks for nothing more', async () => {
  const session = agents.session({ state: 'idle', lastSequence: 400, removedThrough: 400 });
  await agents.open(`/agents/${session.id}`);
  expect(
    await screen.findByText('What happened before was removed because of its age'),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Show earlier' })).toBeNull();
  const reads = hub.requests.filter(({ path }) => path.endsWith('/events'));
  expect(reads.map(({ query }) => query['after'])).toEqual(['400']);
});
