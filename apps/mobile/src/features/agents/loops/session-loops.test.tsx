import type { AgentSession } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { comingTime } from '@/time/format-time';

import { installFakeAgents } from '../testing/fake-agents';
import { openDetails } from '../testing/open-details';
import { howOften } from './loop-words';

const agents = installFakeAgents();
const { hub } = agents;

const inMinutes = (minutes: number) => new Date(Date.now() + minutes * 60_000).toISOString();
const build = {
  id: '6a1b0c52-0d0e-4f3b-9a53-0a8a2b1c3d4e',
  prompt: 'Look at the build',
  schedule: '*/10 * * * *',
  nextAt: inMinutes(7),
};
const tests = {
  id: '0b9e6f0e-0c1c-4a52-8d43-5a1c2f7b9e10',
  prompt: '/loop fix the tests',
  pacesItself: true,
  nextAt: inMinutes(30),
};
const button = (name: string) => screen.findByRole('button', { name });
const at = (time: string) => comingTime(time, Date.now());

async function openWith(loops: AgentSession['loops']) {
  const session = agents.session({ state: 'idle', loops });
  await agents.open(`/agents/${session.id}`);
  await openDetails();
  return session;
}

test('a session shows what repeats and when next, on every device at once', async () => {
  const session = await openWith([build, tests]);
  expect(await screen.findByText(`Next round at ${at(build.nextAt)}`)).toBeOnTheScreen();
  fireEvent.press(
    await button(`Show the loops. 2 loops, next at ${at(build.nextAt)}: Look at the build`),
  );
  expect(
    await screen.findByText(`Every 10 minutes, next at ${at(build.nextAt)}`),
  ).toBeOnTheScreen();
  expect(screen.getByText(`The agent chooses when, next at ${at(tests.nextAt)}`)).toBeOnTheScreen();
  await hub.connect();
  const { nextAt: _, ...running } = tests;
  agents.change(session, { state: 'working', loops: [running] });
  hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
  await button('Hide the loops. Loop, runs now: /loop fix the tests');
});

test.each([
  [600, 'Every 10 minutes'],
  [5400, 'Every 90 minutes'],
  [7200, 'Every 2 hours'],
])('a loop of %d seconds says how often it comes', (everySeconds, often) => {
  expect(howOften({ id: build.id, prompt: build.prompt, everySeconds })).toBe(often);
});

test('the owner stops one loop, and the other stays', async () => {
  const session = await openWith([build, tests]);
  const stopped: unknown[] = [];
  hub.answer('delete', '/agent-sessions/{sessionId}/loops/{loopId}', ({ path }) => {
    stopped.push(path);
    agents.change(session, { loops: [tests] });
    return undefined;
  });
  fireEvent.press(
    await button(`Show the loops. 2 loops, next at ${at(build.nextAt)}: Look at the build`),
  );
  fireEvent.press(await button('Stop the loop: Look at the build'));
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: /Look at the build/ })).not.toBeOnTheScreen(),
  );
  await button('Stop the loop: /loop fix the tests');
  expect(stopped).toEqual([`/agent-sessions/${session.id}/loops/${build.id}`]);
});
