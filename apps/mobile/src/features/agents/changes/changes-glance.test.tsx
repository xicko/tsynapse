import type { AgentFolderChanges, AgentSession } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents, noChanges } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const changesPath = '/agent-sessions/{sessionId}/changes';
const entry = (name: string) => screen.findByRole('button', { name });

const noEntry = () => screen.queryByRole('button', { name: /files? changed$/ });

const changes = (count: number, fields: Partial<AgentFolderChanges> = {}): AgentFolderChanges => ({
  ...noChanges,
  files: Array.from({ length: count }, (_, index) => ({
    path: `src/page-${index}.ts`,
    kind: 'change',
    added: 1,
    removed: 0,
    version: '1',
  })),
  ...fields,
});

async function openSession(fields: Partial<AgentSession> = {}) {
  const session = agents.session({ state: 'idle', ...fields });
  await agents.open(`/agents/${session.id}`);
  await screen.findByLabelText('Message to the agent');
  return session;
}

test('the line above the field counts the changed files and leads to them', async () => {
  hub.answer('get', changesPath, changes(2, { unlisted: 3 }));
  await openSession();
  fireEvent.press(await entry('5 files changed'));
  expect(await screen.findByText(/^5 files in shop on /)).toBeOnTheScreen();
});

test('without a change, and in a folder that cannot tell, the line stays away', async () => {
  let answer = changes(0);
  hub.answer('get', changesPath, () => answer);
  const session = await openSession();
  await hub.connect();
  await agents.wait(1_000);
  expect(noEntry()).toBeNull();
  const before = hub.countOf('get', changesPath);
  answer = changes(2, { obstacle: 'no_git' });
  agents.change(session, { state: 'working' });
  hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
  await waitFor(() => expect(hub.countOf('get', changesPath)).toBeGreaterThan(before));
  await agents.wait(1_000);
  expect(noEntry()).toBeNull();
});

test('changes that did not load say so in the same place, and a press tries again', async () => {
  hub.fail('get', changesPath, 500);
  await openSession();
  const failed = await entry('Changes did not load. Try again');
  const before = hub.countOf('get', changesPath);
  hub.answer('get', changesPath, changes(2));
  fireEvent.press(failed);
  expect(await entry('2 files changed')).toBeOnTheScreen();
  expect(hub.countOf('get', changesPath)).toBe(before + 1);
  expect(screen.queryByText(/did not load/)).toBeNull();
});

test('a hub that does not know the changes yet is no failure', async () => {
  hub.fail('get', changesPath, 404);
  await openSession();
  await waitFor(() => expect(hub.countOf('get', changesPath)).toBeGreaterThan(0));
  await agents.wait(1_000);
  expect(screen.queryByText(/did not load/)).toBeNull();
});

test('a question has no folder to look at', async () => {
  await openSession({ question: true });
  await agents.wait(1_000);
  expect(hub.countOf('get', changesPath)).toBe(0);
});
