import type { Terminal } from '@tsynapse/api';
import { tamaguiConfig } from '@tsynapse/ui';
import { contrast, toRgb } from '@tsynapse/ui/testing';
import { waitFor, within } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';

import { computer, installFakeAgents } from '@/features/agents/testing/fake-agents';
import { json, problem } from '@/testing/fake-hub';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

const agents = installFakeAgents();
const { hub, known } = agents;
const besideText = 3;

const terminal = (fields: Partial<Terminal> = {}): Terminal => ({
  id: '0198c1a2-0000-7000-8000-000000000001',
  nodeId: 'desk',
  createdAt: '2026-01-02T03:04:05Z',
  ...fields,
});

let terminals: readonly Terminal[] = [];

beforeEach(() => {
  terminals = [];
  hub.answer('get', '/terminals', () => ({ items: terminals }));
});
afterEach(restoreWindow);

describe.each([
  ['the bar', 390, 'tab-list', 'tab'],
  ['the sidebar', 1280, 'sidebar', 'link'],
] as const)('%s', (_, width, place, role) => {
  const entry = (name: string) =>
    within(screen.getByTestId(place)).getByRole(role, { name: new RegExp(`^${name}`) });
  const dots = (name: string) =>
    within(entry(name)).queryAllByTestId('live-dot', { includeHiddenElements: true });
  const wantEntry = (label: string, isLive: boolean) =>
    waitFor(() => {
      const name = String(label.split(',')[0]);
      expect(entry(name)).toHaveAccessibleName(label);
      expect(dots(name)).toHaveLength(isLive ? 1 : 0);
    });
  const open = async () => {
    resizeWindow(width);
    await agents.open('/devices');
    await hub.connect();
  };
  const announce = (sessionId: string) =>
    hub.publish({ type: 'agent.session.updated', data: { sessionId } });

  test('marks agents that work, beside what waits, until they are done', async () => {
    const session = agents.session({ state: 'waiting' });
    agents.approval(session);
    agents.session({ state: 'starting' });
    agents.session({ state: 'idle' });
    agents.session({ state: 'failed', continues: 'limit' });
    await open();
    await wantEntry('Agents, 1 request waits, 2 at work', true);
    expect(within(entry('Agents')).getByText('1')).toBeOnTheScreen();
    for (const { id } of known.sessions) {
      agents.change({ ...session, id }, { state: 'idle' });
      announce(id);
    }
    await wantEntry('Agents, 1 request waits', false);
  });

  test('asks an older hub for one state after the other', async () => {
    agents.session({ state: 'waiting' });
    agents.session({ state: 'working' });
    agents.session({ state: 'idle' });
    hub.respond('get', '/agent-sessions', ({ query }) =>
      query['state'] === 'at_work'
        ? problem(422, { detail: 'validation failed' })
        : json(200, { items: known.sessions.filter(({ state }) => state === query['state']) }),
    );
    await open();
    await wantEntry('Agents, 2 at work', true);
  });

  test('marks no agent whose computer is away or gone', async () => {
    agents.session({ state: 'working', nodeId: 'desk' });
    agents.session({ state: 'working', nodeId: 'removed' });
    await open();
    await wantEntry('Agents, 1 at work', true);
    known.nodes = [computer('desk', { connected: false }), computer('laptop')];
    hub.publish({ type: 'node.updated', data: { nodeId: 'desk' } });
    await wantEntry('Agents', false);
    known.nodes = [computer('desk')];
    hub.publish({ type: 'node.updated', data: { nodeId: 'desk' } });
    await wantEntry('Agents, 1 at work', true);
  });

  test('marks open terminals on computers that are there', async () => {
    await open();
    await wantEntry('Terminals', false);
    const change = (...next: readonly Terminal[]) => {
      terminals = next;
      hub.publish({ type: 'terminals.updated', data: undefined });
    };
    change(terminal());
    await wantEntry('Terminals, 1 open', true);
    change(terminal(), terminal({ id: 'other', deviceId: 'phone' }));
    await wantEntry('Terminals, 2 open', true);
    change(terminal({ away: true }), terminal({ id: 'other', ended: true }));
    await wantEntry('Terminals', false);
    change(terminal({ nodeId: 'removed' }));
    await agents.wait(100);
    await wantEntry('Terminals', false);
  });

  test('marks nothing while the hub is missing', async () => {
    agents.session({ state: 'working' });
    terminals = [terminal()];
    await open();
    await wantEntry('Agents, 1 at work', true);
    await wantEntry('Terminals, 1 open', true);
    hub.reachable = false;
    hub.disconnect();
    await agents.wait(1_000);
    await wantEntry('Agents, 1 at work', true);
    await agents.wait(4_000);
    await wantEntry('Agents', false);
    await wantEntry('Terminals', false);
  });
});

test('something live is no reason to look at the edge of the bar', async () => {
  resizeWindow(390);
  terminals = [terminal()];
  await agents.open('/devices');
  expect(await screen.findByRole('tab', { name: 'Terminals, 1 open' })).toBeOnTheScreen();
  expect(screen.queryAllByTestId('notice-beside', { includeHiddenElements: true })).toEqual([]);
});

test.each(['light', 'dark'] as const)('the dot is seen on the %s theme', (theme) => {
  const { successText, surface, accentSurface, control } = tamaguiConfig.themes[theme];
  for (const behind of [surface, accentSurface, control]) {
    expect(contrast(toRgb(successText.val), toRgb(behind.val))).toBeGreaterThanOrEqual(besideText);
  }
});
