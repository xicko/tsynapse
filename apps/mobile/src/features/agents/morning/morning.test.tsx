import type { AgentMorning, AgentSession } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { screenFor } from '@/features/services/opened-message';
import { createGate } from '@/testing/gate';

import { installFakeAgents } from '../testing/fake-agents';

import { morningParts } from './morning-parts';

const agents = installFakeAgents();
const { hub } = agents;

const parts = ['Needs your answer', 'Failed', 'Finished'] as const;

function night(items: readonly AgentSession[], counts: Partial<AgentMorning> = {}): AgentMorning {
  const morning = {
    since: new Date(Date.now() - 12 * 3_600_000).toISOString(),
    finished: 0,
    failed: 0,
    waiting: 0,
    working: 0,
    items: [...items],
    ...counts,
  };
  hub.answer('get', '/agent-morning', morning);
  return morning;
}

test('the page lists what ran by itself, what needs an answer first', async () => {
  const done = agents.session({ title: 'Tidy the tests', state: 'idle' });
  const asks = agents.session({ title: 'Update the docs', state: 'idle', unanswered: 'Bash' });
  const broken = agents.session({ title: 'Move the parser', state: 'failed' });
  const morning = night([done, broken, asks], { finished: 1, failed: 1, waiting: 1 });
  expect(morningParts(morning).map(({ title }) => title)).toEqual(parts);
  const app = await agents.open('/agents/away');
  expect(
    await screen.findByText('1 finished · 1 failed · 1 waits for your answer'),
  ).toBeOnTheScreen();
  for (const name of parts) expect(screen.getByRole('heading', { name })).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /Move the parser/ }));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${broken.id}`));
});

test('a quiet night says so', async () => {
  night([]);
  await agents.open('/agents/away');
  expect(await screen.findByText('Nothing ran by itself')).toBeOnTheScreen();
});

test('without the hub the page can be tried again', async () => {
  hub.fail('get', '/agent-morning', 500);
  await agents.open('/agents/away');
  expect(await screen.findByText('Could not load agents')).toBeOnTheScreen();
});

test('the message of the morning opens the page', () => {
  expect(screenFor({ category: 'morning' })).toBe('/agents/away');
});

test('what is left for the owner is asked for together with the night', async () => {
  const gate = createGate();
  hub.answer('get', '/agent-morning', async () => {
    await gate.pass();
    return night([]);
  });
  await agents.open('/agents/away');
  await waitFor(() => expect(gate.wasReached()).toBe(true));
  expect(hub.countOf('get', '/agent-todos')).toBe(1);
  gate.open();
  expect(await screen.findByText('Nothing ran by itself')).toBeOnTheScreen();
});
