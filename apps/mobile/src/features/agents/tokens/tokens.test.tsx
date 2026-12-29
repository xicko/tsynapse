import type { ProjectTokenUse } from '@tsynapse/api';
import { fireEvent, screen, within } from '@testing-library/react-native';

import { startOfDay } from '@/time/start-of-day';

import { computer, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub, known } = agents;

const inPlace = { kept: false, pinned: false, archived: false } as const;
const none = { input: 0, cacheWrite: 0, cacheRead: 0, output: 0 };
const some = { input: 5_880, cacheWrite: 748_911, cacheRead: 21_744_129, output: 183_863 };

const sessionOf = (provider: 'claude' | 'codex', fields = {}) =>
  agents.session({ ...inPlace, nodeId: 'desk', provider, state: 'working', ...fields });

const answer = (use: ProjectTokenUse) => hub.answer('get', '/agent-token-use', { items: [use] });

const card = () => screen.findByRole('button', { name: /^shop, Working/ });

beforeEach(() => {
  known.nodes = [computer('desk'), computer('laptop')];
});

test('a project tells what it used today and in its week, without what the cache gave', async () => {
  const { id } = agents.project(sessionOf('claude'));
  const weekBegan = new Date(startOfDay(Date.now(), 1).getTime() + 60_000).toISOString();
  const week = { ...some, output: 13_400_000 };
  answer({ projectId: id, today: some, week, weekBegan, uncounted: ['laptop'] });
  await agents.open('/agents');
  const line = '939k tokens today · 14M since the weekly limit reset';
  expect(await within(await card()).findByText(line)).toBeOnTheScreen();
  await agents.open(`/agents/projects/${id}`);
  expect(
    await screen.findByText('939k tokens today · 14M since yesterday 00:01'),
  ).toBeOnTheScreen();
  expect(screen.getByText('Tokens of laptop may be missing')).toBeOnTheScreen();
});

test('a day without tokens is not told', async () => {
  const { id } = agents.project(sessionOf('claude'));
  answer({ projectId: id, today: none, week: some, uncounted: [] });
  await agents.open('/agents');
  expect(
    await within(await card()).findByText('939k tokens since the weekly limit reset'),
  ).toBeOnTheScreen();
});

test('a hub that does not know tokens leaves the card as it was', async () => {
  agents.project(sessionOf('claude'));
  hub.fail('get', '/agent-token-use', 404, { title: 'Not Found' });
  await agents.open('/agents');
  expect(within(await card()).queryByText(/tokens/)).not.toBeOnTheScreen();
});

test('a row names the program only where the sessions of a project use several', async () => {
  const one = agents.project(sessionOf('claude', { tokens: some }), [sessionOf('claude')]);
  await agents.open(`/agents/projects/${one.id}`);
  expect(await screen.findByText('· 939k tokens')).toBeOnTheScreen();
  expect(screen.getAllByText('desk').length).toBeGreaterThan(1);
  expect(screen.queryByText('desk · Claude Code')).not.toBeOnTheScreen();
  const mixed = agents.project(sessionOf('claude'), [sessionOf('codex')]);
  await agents.open(`/agents/projects/${mixed.id}`);
  expect(await screen.findByText('desk · Claude Code')).toBeOnTheScreen();
  expect(screen.getByText('desk · Codex')).toBeOnTheScreen();
});

test('the details name all four kinds exactly', async () => {
  const session = sessionOf('claude', { tokens: some });
  await agents.open(`/agents/${session.id}`);
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
  expect(await screen.findByText('938,654 used so far')).toBeOnTheScreen();
  for (const count of ['5,880', '748,911', '183,863', '21,744,129']) {
    expect(screen.getByText(count)).toBeOnTheScreen();
  }
});

test('a week that began today is not told beside the day', async () => {
  const { id } = agents.project(sessionOf('claude'));
  const week = { ...some, output: 13_400_000 };
  const weekBegan = new Date(startOfDay(Date.now()).getTime()).toISOString();
  answer({ projectId: id, today: some, week, weekBegan, uncounted: [] });
  await agents.open('/agents');
  expect(await within(await card()).findByText('939k tokens today')).toBeOnTheScreen();
  await agents.open(`/agents/projects/${id}`);
  expect(await screen.findByText('939k tokens today')).toBeOnTheScreen();
});
