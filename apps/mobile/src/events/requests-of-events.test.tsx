import type { AgentProject, AgentSession, HubEvent } from '@tsynapse/api';

import { idOf, installFakeAgents } from '@/features/agents/testing/fake-agents';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

type News = { [E in HubEvent as E['type']]: Pick<E, 'type' | 'data'> }[HubEvent['type']];

const agents = installFakeAgents();
const { hub } = agents;
const oneMinute = 60_000;
const betweenEvents = 3_000;

let manager: AgentSession;
let worker: AgentSession;
let project: AgentProject;

const pages = {
  devices: () => '/devices',
  agents: () => '/agents',
  project: () => `/agents/projects/${project.id}`,
  session: () => `/agents/${worker.id}`,
  notifications: () => '/notifications',
} satisfies Record<string, () => string>;
type PageName = keyof typeof pages;

const openPage = async (name: PageName) => {
  await agents.open(pages[name]());
  await hub.connect();
  await agents.wait(oneMinute);
  hub.requests.length = 0;
};

const askedBeyond = async (most: number) => {
  await agents.wait(betweenEvents);
  const requests = hub.requests.map(({ method, path }) => `${method} ${path}`);
  hub.requests.length = 0;
  return requests.length > most ? requests : [];
};

const works = (step: number) => {
  agents.change(worker, {
    lastSequence: step,
    lastTool: `tool ${step}`,
    updatedAt: new Date().toISOString(),
  });
  agents.announce(worker);
};

beforeEach(() => {
  resizeWindow(1280);
  manager = agents.session({ title: 'Lead' });
  worker = agents.session({ title: 'Work', role: 'worker' });
  project = agents.project(manager, [worker]);
  hub.answer('get', '/agent-morning', {
    items: [],
    since: worker.createdAt,
    failed: 0,
    finished: 0,
    waiting: 0,
    working: 0,
  });
  hub.answer('get', '/terminals', { items: [] });
  hub.answer('get', '/notifications', { items: [] });
});
afterEach(restoreWindow);

describe.each([
  ['devices', 1, 1],
  ['agents', 1, 3],
  ['project', 1, 3],
  ['session', 2, 5],
] as const)('on the page %s', (page, mostForOne, mostForAnEnd) => {
  test('numbers cost nothing, and an agent at work next to nothing', async () => {
    await openPage(page);

    agents.announce(worker, { room: { used: 5_000, size: 200_000 }, lastSequence: 4 });
    expect(await askedBeyond(0)).toEqual([]);

    works(5);
    expect(await askedBeyond(mostForOne)).toEqual([]);

    for (let step = 6; step < 36; step += 1) works(step);
    expect(await askedBeyond(2 * mostForOne)).toEqual([]);
  });

  test('an agent that ends asks again only for what counts it', async () => {
    await openPage(page);
    agents.change(worker, { state: 'idle', updatedAt: new Date().toISOString() });
    agents.announce(worker);
    expect(await askedBeyond(mostForAnEnd)).toEqual([]);
  });

  test.each<[News, number]>([
    [{ type: 'agent.event.created', data: { sessionId: idOf(1), sequence: 9 } }, 0],
    [{ type: 'agent.helper.updated', data: { sessionId: idOf(1), revision: 9 } }, 0],
    [{ type: 'agent.limits.updated', data: undefined }, 2],
    [{ type: 'device.updated', data: { deviceId: 'phone' } }, 3],
    [{ type: 'node.updated', data: { nodeId: 'desk' } }, 4],
    [{ type: 'notification.created', data: { notificationId: 'one', deviceId: 'phone' } }, 1],
  ])('$type costs its queries once, also in a crowd', async (news, most) => {
    await openPage(page);
    hub.publish(news);
    expect(await askedBeyond(most)).toEqual([]);
    for (let count = 0; count < 20; count += 1) hub.publish(news);
    expect(await askedBeyond(2 * most)).toEqual([]);
  });
});

test.each<News>([
  { type: 'notification.created', data: { notificationId: 'one', deviceId: 'phone' } },
  { type: 'notification.dismissed', data: { deviceId: 'phone' } },
  { type: 'notification.deleted', data: { notificationId: 'one' } },
])('a crowd of $type asks for the list twice', async (news) => {
  hub.answer('get', '/notification-senders', { items: [] });
  await openPage('notifications');
  for (let count = 0; count < 20; count += 1) {
    hub.publish(news);
    await agents.wait(50);
  }
  await agents.wait(betweenEvents);
  expect(hub.requests.filter(({ path }) => path === '/notifications')).toHaveLength(2);
});
