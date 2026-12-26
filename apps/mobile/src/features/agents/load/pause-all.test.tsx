import type { AgentLoadLimit } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '../testing/fake-agents';
import { openPart } from '../testing/open-part';

const agents = installFakeAgents();
const { hub, known } = agents;

const at = '2026-01-02T03:04:05Z';

let limits: AgentLoadLimit[] = [];

const loadOf = (nodeId: string, sessionId: string) => ({
  nodeId,
  measuredAt: new Date().toISOString(),
  seconds: 3,
  processor: { count: 16, agents: 30, others: 12 },
  memory: { total: 100, agents: 10, others: 60 },
  sessions: [{ sessionId, processor: 30, memory: 10, processes: 3 }],
});

beforeEach(() => {
  limits = [{ nodeId: 'desk', percent: 40, changedAt: at }];
  known.nodes = [computer('desk'), { ...computer('laptop'), connected: false }];
  const session = agents.session({ title: 'title works' });
  hub.answer('get', '/agent-load-limits', () => ({ items: limits }));
  hub.answer('get', '/agent-load', { items: [loadOf('desk', session.id)], problems: [] });
  hub.answer('put', '/agent-pause', () => {
    limits = [
      { nodeId: 'desk', percent: 0, changedAt: at, pausedAt: at, formerPercent: 40 },
      { nodeId: 'laptop', percent: 0, changedAt: at, pausedAt: at },
    ];
    return { items: limits.map((limit) => ({ ...limit, holds: limit.nodeId === 'desk' })) };
  });
  hub.answer('delete', '/agent-pause', () => {
    limits = [{ nodeId: 'desk', percent: 40, changedAt: at }];
    return { items: limits.map((limit) => ({ ...limit, holds: true })) };
  });
});

test('one press pauses the agents of every computer, and the list says so until they go on', async () => {
  await agents.open('/agents?tab=load');
  fireEvent.press(await screen.findByRole('button', { name: 'Pause all agents' }));
  await screen.findByRole('button', { name: 'Let all agents go on' });
  await openPart('Agents');
  expect(await screen.findByText('All agents are paused')).toBeOnTheScreen();
  expect(hub.countOf('put', '/agent-pause')).toBe(1);
  fireEvent.press(await screen.findByRole('button', { name: 'Let all agents go on' }));
  await waitFor(() => expect(screen.queryByText('All agents are paused')).not.toBeOnTheScreen());
  expect(hub.countOf('delete', '/agent-pause')).toBe(1);
});

test('the page names a computer that is away and pauses later', async () => {
  await agents.open('/agents/load');
  expect(await screen.findByText(/^Nothing is ended\./)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Pause all agents' }));
  expect(
    await screen.findByText(/^Paused since .* laptop pauses as soon as it connects\.$/),
  ).toBeOnTheScreen();
});

test('a computer that is too old to pause is named, and not every agent is called paused', async () => {
  known.nodes = [computer('desk'), computer('laptop')];
  hub.answer('put', '/agent-pause', () => {
    limits = [{ nodeId: 'desk', percent: 0, changedAt: at, pausedAt: at, formerPercent: 40 }];
    return {
      items: [
        ...limits.map((limit) => ({ ...limit, holds: true })),
        { nodeId: 'laptop', changedAt: at, holds: false, problem: 'too old' },
      ],
    };
  });
  await agents.open('/agents?tab=load');
  fireEvent.press(await screen.findByRole('button', { name: 'Pause all agents' }));
  await screen.findByRole('button', { name: 'Let all agents go on' });
  await openPart('Agents');
  expect(await screen.findByText('Agents are paused, but not on laptop')).toBeOnTheScreen();
  expect(screen.queryByText('All agents are paused')).toBeNull();
});

test('a computer that does not take it and a hub that is too old are named', async () => {
  hub.answer('put', '/agent-pause', () => {
    limits = [{ nodeId: 'desk', percent: 0, changedAt: at, pausedAt: at }];
    return { items: limits.map((limit) => ({ ...limit, holds: false, problem: 'no' })) };
  });
  await agents.open('/agents/load');
  fireEvent.press(await screen.findByRole('button', { name: 'Pause all agents' }));
  expect(await screen.findByText('No.')).toBeOnTheScreen();
  hub.fail('delete', '/agent-pause', 404);
  fireEvent.press(await screen.findByRole('button', { name: 'Let all agents go on' }));
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
  await waitFor(() =>
    expect(screen.getByRole('button', { name: 'Let all agents go on' })).toBeEnabled(),
  );
});
