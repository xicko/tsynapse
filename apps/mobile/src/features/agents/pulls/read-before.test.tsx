import type { AgentPullRequestAnswer, AgentPullRequestList } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAppState } from '@/testing/fake-app-state';

import { computer, installFakeAgents } from '../testing/fake-agents';
import { answered, pull, wholePull } from '../testing/fake-pull';

jest.mock('@/saved/own-contract', () => ({ ownContract: () => 'one' }));

const app = installFakeAppState();
const agents = installFakeAgents();
const { hub } = agents;
const listPath = '/agent-projects/{projectId}/pull-requests';
const onePath = '/agent-projects/{projectId}/pull-requests/{number}';
const fiveMinutes = 5 * 60_000;

const button = (name: string | RegExp) => screen.findByRole('button', { name });

function shop(): string {
  agents.known.nodes = [computer('desk', { capabilities: ['agent', 'terminal'] })];
  const manager = agents.session({ title: 'Release', state: 'idle' });
  return agents.project(manager, [], { repository: 'github.com/someone/shop' }).id;
}

async function closeFor(duration: number) {
  app.change('background');
  screen.unmount();
  await agents.wait(duration);
}

function later<Answer>() {
  const { promise, resolve } = Promise.withResolvers<Answer>();
  return { answer: () => promise, arrive: resolve };
}

const named = (title: string) => answered(wholePull({ title }), { mayChange: true });

async function readOnce(page: string) {
  hub.answer('get', onePath, named('Keep the cart'));
  await agents.open(page);
  expect(await screen.findByText('Keep the cart')).toBeOnTheScreen();
  await closeFor(fiveMinutes);
}

test('a pull request read before is there at once with its age, and merges after the new look', async () => {
  const page = `/agents/pulls/${shop()}/12`;
  await readOnce(page);
  const look = later<AgentPullRequestAnswer>();
  hub.answer('get', onePath, look.answer);
  await agents.open(page);
  expect(screen.getByText('Keep the cart')).toBeOnTheScreen();
  expect(await screen.findByText(/ · as of .+, asking again…$/)).toBeOnTheScreen();
  await agents.wait(1_000);
  expect(await button('Merge…')).toBeDisabled();
  look.arrive(named('Keep it longer'));
  expect(await screen.findByText('Keep it longer')).toBeOnTheScreen();
  expect(screen.queryByText(/as of/)).not.toBeOnTheScreen();
  await waitFor(() => expect(screen.getByRole('button', { name: 'Merge…' })).toBeEnabled());
});

test('without an answer the old page stays and does not merge until a repeat succeeds', async () => {
  const page = `/agents/pulls/${shop()}/12`;
  await readOnce(page);
  hub.answer('get', onePath, { nodeId: 'desk', obstacle: 'unreachable', mayChange: false });
  await agents.open(page);
  const notice = 'GitHub did not answer. Showing saved data.';
  expect(await screen.findByText(notice)).toBeOnTheScreen();
  expect(screen.getByText(/ · as of [^,]+$/)).toBeOnTheScreen();
  expect(await button('Merge…')).toBeDisabled();
  hub.answer('get', onePath, named('Keep the cart'));
  fireEvent.press(await button('Retry'));
  await waitFor(() => expect(screen.getByRole('button', { name: 'Merge…' })).toBeEnabled());
  expect(screen.queryByText(/as of/)).not.toBeOnTheScreen();
});

test('an app that comes back after an hour says the age of its page until the new look is there', async () => {
  hub.answer('get', onePath, named('Keep the cart'));
  await agents.open(`/agents/pulls/${shop()}/12`);
  expect(await screen.findByText('Keep the cart')).toBeOnTheScreen();
  await waitFor(() => expect(screen.getByRole('button', { name: 'Merge…' })).toBeEnabled());
  app.change('background');
  await agents.wait(12 * fiveMinutes);
  const look = later<AgentPullRequestAnswer>();
  hub.answer('get', onePath, look.answer);
  app.change('active');
  expect(await screen.findByText(/ · as of .+, asking again…$/)).toBeOnTheScreen();
  expect(await button('Merge…')).toBeDisabled();
  look.arrive(named('Keep it longer'));
  expect(await screen.findByText('Keep it longer')).toBeOnTheScreen();
  await waitFor(() => expect(screen.getByRole('button', { name: 'Merge…' })).toBeEnabled());
});

test('the way back from a pull request asks for the list again', async () => {
  hub.answer('get', listPath, { nodeId: 'desk', total: 1, items: [pull(12)] });
  hub.answer('get', onePath, named('Keep the cart'));
  await agents.open(`/agents/pulls/${shop()}`);
  fireEvent.press(await button(/^#12 Change 12/));
  expect(await screen.findByText('Keep the cart')).toBeOnTheScreen();
  await agents.wait(fiveMinutes);
  expect(hub.countOf('get', listPath)).toBe(1);
  hub.answer('get', listPath, { nodeId: 'desk', total: 1, items: [pull(13)] });
  fireEvent.press(await button('Back'));
  expect(await button(/^#13 Change 13/)).toBeOnTheScreen();
  expect(hub.countOf('get', listPath)).toBe(2);
});

test('the list read before is there at once, and the new one takes its place', async () => {
  const listOf = (number: number): AgentPullRequestList => ({
    nodeId: 'desk',
    total: 1,
    items: [pull(number)],
  });
  const page = `/agents/pulls/${shop()}`;
  hub.answer('get', listPath, listOf(12));
  await agents.open(page);
  expect(await button(/^#12 Change 12/)).toBeOnTheScreen();
  await closeFor(fiveMinutes);
  const look = later<AgentPullRequestList>();
  hub.answer('get', listPath, look.answer);
  await agents.open(page);
  expect(screen.getByRole('button', { name: /^#12 Change 12/ })).toBeOnTheScreen();
  expect(await screen.findByText(/^1 open as of .+\. Asking desk again…$/)).toBeOnTheScreen();
  look.arrive(listOf(13));
  expect(await button(/^#13 Change 13/)).toBeOnTheScreen();
  expect(screen.getByText('1 open. Asked through desk.')).toBeOnTheScreen();
});

test('a pull request opened for the first time begins with what its row said', async () => {
  hub.answer('get', listPath, { nodeId: 'desk', total: 1, items: [pull(12, { draft: true })] });
  const look = later<AgentPullRequestAnswer>();
  hub.answer('get', onePath, look.answer);
  const project = shop();
  const opened = await agents.open(`/agents/pulls/${project}`);
  fireEvent.press(await button(/^#12 Change 12/));
  await waitFor(() => expect(opened.getPathname()).toBe(`/agents/pulls/${project}/12`));
  const branch = await screen.findByText('change-12 → main', { includeHiddenElements: true });
  expect(branch).toBeOnTheScreen();
  expect(screen.getByRole('status', { name: 'Asking GitHub…' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Merge…' })).not.toBeOnTheScreen();
  look.arrive(named('Keep the cart'));
  expect(await button('Merge…')).toBeOnTheScreen();
});
