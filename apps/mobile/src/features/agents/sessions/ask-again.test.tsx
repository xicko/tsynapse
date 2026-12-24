import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createGate } from '@/testing/gate';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const messagesPath = '/agent-sessions/{sessionId}/messages';

const askAgain = () => screen.getByRole('button', { name: 'Let it ask again' });
const sent = () =>
  hub.requests
    .filter(({ method, path }) => method === 'POST' && path.endsWith('/messages'))
    .map(({ body }) => body);
const decisions = () => hub.requests.filter(({ path }) => path.endsWith('/decision'));

function stoppedSession(tool = 'Bash') {
  const session = agents.session({ state: 'idle', unanswered: tool, title: 'title stopped' });
  const approval = agents.approval(session, {
    tool,
    status: 'expired',
    reason: 'nobody answered in time',
  });
  return { session, approval };
}

test('a session that nobody answered says so and asks again with a message, never with a yes', async () => {
  const { session } = stoppedSession();
  const sending = createGate();
  hub.answer('post', messagesPath, async () => {
    await sending.pass();
    agents.change(session, { state: 'working', unanswered: undefined });
    return { queued: false };
  });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText('Stopped, because nobody answered')).toBeOnTheScreen();
  expect(screen.getByText('Stopped, nobody answered')).toBeOnTheScreen();
  fireEvent.press(askAgain());
  await waitFor(() => expect(sending.wasReached()).toBe(true));
  fireEvent.press(askAgain());
  act(() => sending.open());
  await waitFor(() =>
    expect(screen.queryByText('Stopped, because nobody answered')).not.toBeOnTheScreen(),
  );
  expect(sent()).toHaveLength(1);
  expect(JSON.stringify(sent())).toContain('your request to use Bash');
  expect(decisions()).toEqual([]);
});

test.each([
  ['question', 'It asked you a question and did nothing else after that.', 'ask again'],
  ['plan', 'It showed you a plan and changed nothing.', 'Present the plan again'],
])('an unanswered %s is asked again in its own words', async (tool, says, message) => {
  const { session } = stoppedSession(tool);
  hub.answer('post', messagesPath, { queued: false });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText(says)).toBeOnTheScreen();
  fireEvent.press(askAgain());
  await waitFor(() => expect(JSON.stringify(sent())).toContain(message));
});

test('the request that ran out leads back to the session after asking again', async () => {
  const { session, approval } = stoppedSession();
  hub.answer('post', messagesPath, { queued: false });
  const app = await agents.open(`/agents/approvals/${approval.id}`);
  expect(await screen.findByText('Nobody answered in time, which is a no')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Allow' })).toBeNull();
  fireEvent.press(askAgain());
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${session.id}`));
  expect(sent()).toHaveLength(1);
});

test('an old request offers nothing when the agent went on, or stopped for another one', async () => {
  const { session, approval } = stoppedSession();
  agents.change(session, { unanswered: 'Write' });
  await agents.open(`/agents/approvals/${approval.id}`);
  await screen.findByText('Nobody answered in time, which is a no');
  expect(screen.queryByRole('button', { name: 'Let it ask again' })).toBeNull();
});

test('a hub that is away keeps the button and says why', async () => {
  const { session } = stoppedSession('Bash\u202E');
  hub.fail('post', messagesPath, 503, { detail: 'the computer is not connected' });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText(/It asked to use Bash\\u\{202E\}/)).toBeOnTheScreen();
  fireEvent.press(askAgain());
  expect(await screen.findByText('the computer is not connected')).toBeOnTheScreen();
  expect(askAgain()).toBeEnabled();
});

test('the list tells it apart from a finished turn', async () => {
  stoppedSession();
  await agents.open('/agents');
  expect(await screen.findByText('Stopped, nobody answered')).toBeOnTheScreen();
  expect(screen.queryByText('Your turn')).toBeNull();
});
