import type { AgentSession, SeeSessionInputBody } from '@tsynapse/api';
import { act, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';

import { createGate } from '@/testing/gate';

import { useSeenStore } from '../overview/seen-store';
import { installFakeAgents } from '../testing/fake-agents';

import { tellsAtRestAfter, tellsWhileWorkingAfter } from './use-looking';

const agents = installFakeAgents();
const { hub } = agents;

const seenPath = '/agent-sessions/{sessionId}/seen';
const told = () =>
  hub.requests
    .filter(({ method, path }) => method === 'PUT' && path.endsWith('/seen'))
    .map(({ body }) => (body as SeeSessionInputBody).sequence);

beforeEach(() => {
  hub.respond('put', seenPath, () => new Response(null, { status: 204 }));
});

function sessionWith(events: number, fields: Partial<AgentSession> = {}): AgentSession {
  const session = agents.session({ title: 'Repair the shop', seenThrough: 0, ...fields });
  agents.writeMany(session, events);
  return session;
}

async function open(session: AgentSession, last: string) {
  await agents.open(`/agents/${session.id}`);
  await screen.findByText(last);
  await hub.connect();
}

test('what this device showed at rest is told to the hub once', async () => {
  const session = sessionWith(3, { state: 'idle' });
  await open(session, 'event 3');
  await agents.wait(tellsAtRestAfter + 100);
  expect(told()).toEqual([3]);
  await agents.wait(60_000);
  act(() => router.navigate('/agents'));
  await agents.wait(1_000);
  expect(told()).toEqual([3]);
});

test('an answer that takes its time counts, and leaving says nothing twice', async () => {
  const slow = createGate();
  hub.respond('put', seenPath, async () => {
    await slow.pass();
    return new Response(null, { status: 204 });
  });
  const session = sessionWith(3, { state: 'idle' });
  await open(session, 'event 3');
  await agents.wait(tellsAtRestAfter + 100);
  slow.open();
  await agents.wait(1_000);
  act(() => router.navigate('/agents'));
  await agents.wait(1_000);
  expect(told()).toEqual([3]);
});

test('an agent at work is told at most every ten seconds, and the rest on leaving', async () => {
  const session = sessionWith(1, { state: 'working' });
  await open(session, 'event 1');
  for (let second = 0; second < 8; second += 1) {
    agents.writeMany(session, 1);
    agents.announceEvents(session);
    await agents.wait(1_000);
  }
  expect(told()).toEqual([]);
  await agents.wait(tellsWhileWorkingAfter - 7_000);
  expect(told()).toEqual([9]);
  agents.writeMany(session, 1);
  agents.announceEvents(session);
  await screen.findByText('event 10');
  act(() => router.navigate('/agents'));
  await waitFor(() => expect(told()).toEqual([9, 10]));
});

test('a refused word is not repeated at once', async () => {
  hub.respond('put', seenPath, () => new Response(null, { status: 503 }));
  const session = sessionWith(3, { state: 'idle' });
  await open(session, 'event 3');
  await agents.wait(30_000);
  expect(told()).toEqual([3]);
});

test('an older hub is never asked, and this device still remembers', async () => {
  const session = sessionWith(3, { state: 'idle', seenThrough: undefined });
  await open(session, 'event 3');
  await agents.wait(30_000);
  expect(told()).toEqual([]);
  expect(useSeenStore.getState().byHub[hub.url]?.sequences[session.id]).toBe(3);
});

test('what another device showed is not new here, and only the rest is marked', async () => {
  sessionWith(5, { title: 'Read elsewhere', state: 'idle', seenThrough: 5 });
  const partly = sessionWith(5, { title: 'Partly read', state: 'idle', seenThrough: 3 });
  await agents.open('/agents');
  expect(await screen.findByRole('button', { name: /^Partly read, .*, new$/ })).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: /^Read elsewhere, / })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Read elsewhere, .*new/ })).toBeNull();
  act(() => router.navigate(`/agents/${partly.id}`));
  expect(await screen.findByText('Since you looked')).toBeOnTheScreen();
});
