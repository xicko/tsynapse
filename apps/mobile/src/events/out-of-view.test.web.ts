import { createApi, hubEventTypes, type HubEvent } from '@tsynapse/api';
import { focusManager, QueryClient, QueryObserver, type QueryKey } from '@tanstack/react-query';

import { agentKeys } from '@/features/agents/keys';
import { createSessionNews } from '@/features/agents/sessions/session-news';
import { deviceKeys } from '@/features/devices/keys';
import { notificationKeys } from '@/features/notifications/keys';
import { createTurns } from '@/queries/turns';

import { restAfter, staleQueries } from './event-queries';
import { createQueryRefresher } from './query-refresher';

const shown: readonly QueryKey[] = [
  agentKeys.runningSessions,
  agentKeys.projectList,
  agentKeys.session('a'),
  agentKeys.approvals,
  deviceKeys.list,
  notificationKeys.list({}),
];
const settle = () => new Promise((resolve) => setTimeout(resolve, 20));

function openWindow() {
  const fetches: string[] = [];
  const fetch = (request: Request) => {
    fetches.push(new URL(request.url).pathname);
    return Promise.resolve(Response.json({}));
  };
  const api = createApi({ hubUrl: () => 'http://hub.test:7420', fetch });
  const queryClient = new QueryClient({ defaultOptions: { queries: { staleTime: 30_000 } } });
  queryClient.mount();
  const ends = shown.map((queryKey) =>
    new QueryObserver(queryClient, {
      queryKey,
      initialData: [],
      queryFn: () => {
        fetches.push(queryKey.join(' '));
        return [];
      },
    }).subscribe(() => undefined),
  );
  const turns = createTurns();
  const refresher = createQueryRefresher(queryClient, turns);
  const readSessionNews = createSessionNews({ api, queryClient, refresher, turns });
  const hear = (event: HubEvent) =>
    event.type === 'agent.session.updated'
      ? readSessionNews(event.data, staleQueries(event))
      : refresher.refresh(staleQueries(event), restAfter(event));
  const close = () => {
    turns.end();
    for (const end of ends) end();
    queryClient.unmount();
    queryClient.clear();
  };
  return { fetches, hear, refresher, close };
}

const eventOf = (type: HubEvent['type']) =>
  ({
    id: 'event-1',
    type,
    at: '2026-01-02T03:04:05Z',
    data: { sessionId: 'a', deviceId: 'a', nodeId: 'a', approvalId: 'a', jobId: 'a' },
  }) as unknown as HubEvent;

afterEach(() => focusManager.setFocused(undefined));

test('a window that nobody sees asks for nothing, and once for each list when it is seen', async () => {
  focusManager.setFocused(false);
  const { fetches, hear, refresher, close } = openWindow();
  for (let round = 0; round < 3; round += 1) {
    for (const type of hubEventTypes) hear(eventOf(type));
    refresher.refreshAll();
    refresher.startAgain();
    await settle();
  }
  expect(fetches).toEqual([]);

  focusManager.setFocused(true);
  await settle();
  expect([...fetches].sort()).toEqual(shown.map((queryKey) => queryKey.join(' ')).sort());
  close();
});

test('a window that is seen asks for the session at once', async () => {
  focusManager.setFocused(true);
  const { fetches, hear, close } = openWindow();
  hear(eventOf('agent.session.updated'));
  await settle();
  expect(fetches).toContain('/api/v1/agent-sessions/a');
  close();
});
