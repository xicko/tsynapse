import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';

import { forgetNews } from '@/events/use-news';
import { regionAround } from '@/testing/region-around';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();

beforeEach(() => {
  forgetNews('requests');
  agents.hub.answer('get', '/notifications', { items: [] });
});

const review = (text: string) => ({ name: `${text}. Review` });
const one = review('An agent waits for your answer: Bash');
const press = (name: string) => fireEvent.press(screen.getByRole('button', { name }));

test('a request is seen on every page and leads to its own', async () => {
  const session = agents.session();
  const approval = agents.approval(session);
  const app = await agents.open('/copied');
  fireEvent.press(await screen.findByRole('button', one));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/approvals/${approval.id}`));
  expect(screen.queryByRole('button', one)).not.toBeOnTheScreen();

  act(() => router.navigate('/notifications'));
  await agents.wait(1_000);
  expect(app.getPathname()).toBe('/notifications');
  expect(screen.queryByRole('button', one)).not.toBeOnTheScreen();
});

test('a request is news once, and not on each page that opens later', async () => {
  const session = agents.session();
  agents.approval(session);
  await agents.open('/copied');
  expect(regionAround(await screen.findByRole('button', one))).toBe('polite');
  act(() => router.navigate('/notifications'));
  await agents.wait(1_000);
  expect(regionAround(await screen.findByRole('button', one))).toBe('none');

  await agents.hub.connect();
  agents.announceApproval(agents.approval(session));
  const both = await screen.findByRole('button', review('2 agents wait for your answer'));
  expect(regionAround(both)).toBe('polite');
});

test.each([
  ['question', 'An agent asks you something'],
  ['plan', 'An agent has a plan for you to read'],
] as const)('a %s says what it is, and not what it is about', async (kind, text) => {
  const questions = [{ text: 'Which secret?', choices: [], multiple: false }];
  agents.approval(agents.session(), { kind, tool: kind, summary: 'secret', questions });
  await agents.open('/notifications');
  expect(await screen.findByRole('button', review(text))).toBeOnTheScreen();
});

test('several requests lead to their list, and what was listed there is known', async () => {
  const session = agents.session();
  agents.approval(session);
  agents.approval(agents.session());
  const app = await agents.open('/notifications');
  fireEvent.press(await screen.findByRole('button', review('2 agents wait for your answer')));
  await waitFor(() => expect(app.getPathname()).toBe('/agents'));
  act(() => router.navigate('/notifications'));
  await agents.wait(1_000);
  expect(screen.queryByRole('button', { name: /your answer/ })).not.toBeOnTheScreen();
});

test('a hidden line comes back only for another request', async () => {
  const session = agents.session();
  agents.approval(session);
  await agents.open('/notifications');
  await screen.findByRole('button', one);
  press('Hide');
  await agents.wait(1_000);
  expect(screen.queryByRole('button', one)).not.toBeOnTheScreen();

  await agents.hub.connect();
  agents.announceApproval(agents.approval(session, { tool: 'Write' }));
  expect(
    await screen.findByRole('button', review('An agent waits for your answer: Write')),
  ).toBeOnTheScreen();
});

test('the page of a session names only the requests of others', async () => {
  const session = agents.session();
  agents.approval(session);
  await agents.open(`/agents/${session.id}`);
  await agents.wait(1_000);
  expect(screen.queryByRole('button', { name: /your answer/ })).not.toBeOnTheScreen();

  await agents.hub.connect();
  agents.announceApproval(agents.approval(agents.session(), { tool: 'Write' }));
  expect(
    await screen.findByRole('button', review('An agent waits for your answer: Write')),
  ).toBeOnTheScreen();
});
