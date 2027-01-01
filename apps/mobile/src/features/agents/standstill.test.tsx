import type { AgentSession } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { clockTime } from '@/time/format-time';

import { standstillOf } from './standstill';
import { computer, idOf, installFakeAgents } from './testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const minutesAgo = (minutes: number) => new Date(Date.now() - minutes * 60_000).toISOString();
const asleep = (minutes: number) =>
  computer('desk', { connected: false, disconnectedAt: minutesAgo(minutes) });

function headingsAndTitles(): readonly string[] {
  return within(screen.getByTestId('agents-list'))
    .getAllByText(/^(No progress|Working now|Earlier|title .*)$/)
    .map(({ props }) => String(props['children']));
}

test('an agent that is quiet, or whose computer is away, stands above the ones that work', async () => {
  const quietSince = minutesAgo(25);
  agents.known.nodes = [asleep(12), computer('laptop')];
  agents.session({ title: 'title works', nodeId: 'laptop' });
  agents.session({ title: 'title quiet', nodeId: 'laptop', quietSince, lastTool: 'Bash' });
  agents.session({ title: 'title away', nodeId: 'desk' });
  await agents.open('/agents');
  await screen.findByText('No progress');
  expect(headingsAndTitles()).toEqual([
    'No progress',
    'title away',
    'title quiet',
    'Working now',
    'title works',
  ]);
  const quiet = `Quiet since ${clockTime(quietSince, Date.now())}, last: Bash`;
  expect(screen.getByText(`laptop · ${quiet}`)).toBeOnTheScreen();
  expect(screen.getByText(/^desk · Computer offline since /)).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: new RegExp(`^title quiet, ${quiet}`) })).toBeEnabled();
});

test('a session goes back to the others with its next sign of life', async () => {
  const session = agents.session({ title: 'title quiet', quietSince: minutesAgo(30) });
  await agents.open('/agents');
  await screen.findByText('No progress');
  await hub.connect();
  agents.change(session, { quietSince: undefined });
  hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
  await waitFor(() => expect(headingsAndTitles()).toEqual(['Working now', 'title quiet']));
});

test('the page of a session says it too, and offers to wake the computer', async () => {
  agents.known.nodes = [asleep(12)];
  const session = agents.session();
  hub.answer('get', '/devices', {
    items: [
      createDevice({
        id: 'desk',
        displayName: 'desk',
        online: false,
        config: { macAddress: '00:11:22:33:44:55' },
      }),
    ],
  });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText(/^Computer offline since /)).toBeOnTheScreen();
  expect(screen.getByText('desk is not connected')).toBeOnTheScreen();
  expect(await screen.findByRole('button', { name: 'Wake desk' })).toBeOnTheScreen();
  hub.respond('post', '/devices/{deviceId}/wake', () => new Response(null, { status: 202 }));
  fireEvent.press(screen.getByRole('button', { name: 'Wake desk' }));
  expect(
    await screen.findByText(
      'Waiting for desk. It can take up to 3 minutes. What you send meanwhile waits for it.',
    ),
  ).toBeOnTheScreen();
});

test.each([
  ['with a message that waits', 1, true],
  ['without one', 0, false],
])('an ended session %s offers the wake: %s', async (_, count, isOffered) => {
  agents.known.nodes = [asleep(12)];
  const session = agents.session({ state: 'stopped' });
  const message = { id: idOf(90), text: 'go on', createdAt: minutesAgo(1), createdBy: 'phone' };
  hub.answer('get', '/agent-sessions/{sessionId}/messages', {
    items: Array.from({ length: count }, () => message),
  });
  hub.answer('get', '/devices', {
    items: [
      createDevice({ id: 'desk', online: false, config: { macAddress: '00:00:5e:00:53:01' } }),
    ],
  });
  await agents.open(`/agents/${session.id}`);
  await screen.findByLabelText('Message to the agent');
  if (isOffered) {
    expect(await screen.findByRole('button', { name: 'Wake desk' })).toBeOnTheScreen();
  } else {
    await agents.wait(1_000);
    expect(screen.queryByRole('button', { name: 'Wake desk' })).toBeNull();
  }
});

test('only an agent that should be working stands still, and a short break is not told', () => {
  const now = Date.now();
  const session = (fields: Partial<AgentSession>) => agents.session(fields);
  const away = asleep(5);
  for (const state of ['waiting', 'idle', 'stopped', 'failed'] as const) {
    expect(standstillOf(session({ state, quietSince: minutesAgo(30) }), away, now)).toBeUndefined();
  }
  expect(standstillOf(session({}), asleep(0.5), now)).toBeUndefined();
  expect(standstillOf(session({}), computer('desk'), now)).toBeUndefined();
  expect(standstillOf(session({}), undefined, now)).toBeUndefined();
  expect(standstillOf(session({ state: 'starting' }), away, now)).toMatch(
    /^Computer offline since/,
  );
  expect(standstillOf(session({}), computer('desk', { connected: false }), now)).toBe(
    'Computer offline',
  );
  const hidden = session({ quietSince: minutesAgo(30), lastTool: 'Ba\u202Esh' });
  expect(standstillOf(hidden, computer('desk'), now)).toMatch(/last: Ba\\u\{202E\}sh$/);
  const isPaused = true;
  expect(standstillOf(session({}), computer('desk'), now, isPaused)).toMatch(/^Paused/);
  expect(standstillOf(session({}), asleep(12), now, isPaused)).toMatch(/^Computer offline/);
});
