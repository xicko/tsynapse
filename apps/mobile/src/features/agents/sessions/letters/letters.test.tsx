import type { AgentSession } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { setStringAsync } from 'expo-clipboard';

import { installFakeAgents } from '../../testing/fake-agents';

jest.mock('expo-clipboard', () => ({ setStringAsync: jest.fn(() => Promise.resolve(true)) }));

const agents = installFakeAgents();
const news = [
  'News of the workers of this project, put together by tsynapse. The owner did not write this.',
  'Reviewer (1a2b3c) on desk ended its turn. Its branch is agent-1. Its last message:',
  '> ## All is **well**',
  'fix (4d5e6f) on attic failed: the program crashed.',
];

const tell = (session: AgentSession, ...parts: readonly string[]) =>
  agents.write(session, { kind: 'prompt', detail: 'crew', text: parts.join('\n\n') });

test('news of workers are one row, and a press shows what each of them wrote', async () => {
  const session = agents.session({ state: 'idle', role: 'manager' });
  tell(session, ...news);
  await agents.open(`/agents/${session.id}`);
  const row = await screen.findByRole('button', { name: /^News from 2 workers, 1 failed, / });
  expect(screen.queryByText('All is well')).toBeNull();
  expect(screen.queryByText(/^You, /)).toBeNull();
  fireEvent.press(row);
  const sheet = within(await screen.findByTestId('letter-sheet'));
  expect(sheet.getByText('All is well')).toBeOnTheScreen();
  expect(sheet.getByText('Ended its turn. Its branch is agent-1.')).toBeOnTheScreen();
  expect(sheet.getByText('On attic')).toBeOnTheScreen();
  expect(sheet.getByText('Failed. The program crashed.')).toBeOnTheScreen();
  fireEvent.press(sheet.getByRole('button', { name: 'Copy what Reviewer wrote' }));
  expect(setStringAsync).toHaveBeenCalledWith('## All is **well**');
});

test('news of one worker name it, and news in another form are shown whole', async () => {
  const session = agents.session({ state: 'idle', role: 'manager' });
  tell(session, ...news.slice(0, 3));
  tell(session, 'News.', 'something else', '> happened');
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByRole('button', { name: /^News from Reviewer, / })).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /^News from the workers, / }));
  expect(await screen.findByText('News.\n\nsomething else\n\n> happened')).toBeOnTheScreen();
});

test('a found place in the news opens them', async () => {
  const session = agents.session({ state: 'idle', role: 'manager' });
  tell(session, ...news);
  await agents.open(`/agents/${session.id}?at=1`);
  expect(await screen.findByText('All is well')).toBeOnTheScreen();
});

test('a long task of the manager is one row too', async () => {
  const session = agents.session({ state: 'idle', begunBy: 'manager' });
  const task = Array.from({ length: 30 }, (_, index) => `> - part ${index + 1}`).join('\n');
  const text = `The manager of this project, another agent, gives you this task:\n\n${task}`;
  agents.write(session, { kind: 'prompt', detail: 'manager', text });
  await agents.open(`/agents/${session.id}`);
  const row = await screen.findByRole('button', { name: /^Task from the manager, / });
  expect(screen.queryByText('part 1')).toBeNull();
  fireEvent.press(row);
  expect(await screen.findByText('part 1')).toBeOnTheScreen();
  expect(screen.getByText(/^Written by another agent, /)).toBeOnTheScreen();
});

test('the news of a worker lead to its session, where its whole text is', async () => {
  const manager = agents.session({ state: 'idle', role: 'manager' });
  const worker = agents.session({ state: 'idle', role: 'worker', title: 'The work of fix' });
  agents.project(manager, [worker]);
  const who = `fix (${worker.id.slice(-6)}) on desk ended its turn. Its last message:`;
  tell(manager, news[0] ?? '', who, '> It works.\n> \n> […]\n> \n> Nothing is open.');
  await agents.open(`/agents/${manager.id}`);
  fireEvent.press(await screen.findByRole('button', { name: /^News from fix, / }));
  const open = await screen.findByRole('button', { name: 'Open the session of fix' });
  await waitFor(() => expect(open).toBeEnabled());
  fireEvent.press(open);
  await waitFor(() => expect(screen).toHavePathname(`/agents/${worker.id}`));
});
