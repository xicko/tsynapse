import { createApi, socketUrl, type Api, type HubEvent } from '@tsynapse/api';
import { QueryClientProvider, type QueryClient } from '@tanstack/react-query';
import { createContext, use, useEffect, useState, type ReactNode } from 'react';
import { Platform } from 'react-native';

import { forgetDeleted, restAfter, staleQueries } from '@/events/event-queries';
import {
  createEventsConnection,
  type EventsConnection,
  type Ready,
} from '@/events/events-connection';
import { createQueryRefresher } from '@/events/query-refresher';
import { createSessionNews } from '@/features/agents/sessions/session-news';
import { chosenLanguage } from '@/language/language';
import { createTurns } from '@/queries/turns';
import { keepSaving, restoreQueries } from '@/saved/saved-queries';

import { isLoopback } from './address';
import { hubFetch } from './hub-fetch';
import { createHubRoute, type HubRoute } from './hub-route';
import { rememberHeard } from './last-heard';
import { triedAgainLater } from './let-pass';
import { followAppLifecycle } from './lifecycle';
import { watchNetwork, type NetworkHandlers } from './network';
import { createPhoneConsents } from './phone-consent';
import { createQueryClient } from './query-client';
import { ownDeviceId } from '@/features/devices/device-options';
import { unwrap } from './unwrap';

type HubListener = {
  readonly onEvent: (event: HubEvent) => void;
  readonly onReady: (ready: Ready) => void;
};

export type HubSession = {
  readonly hubUrl: string;
  readonly route: HubRoute;
  readonly api: Api;
  readonly events: EventsConnection;
  readonly queryClient: QueryClient;
  readonly listen: (listener: HubListener) => () => void;
  readonly watchWay: (handlers: NetworkHandlers) => () => void;
  readonly isOver: () => boolean;
  readonly begin: () => () => void;
};

const eventsPath = Platform.OS === 'web' ? '/events?heartbeat=5' : '/events';

const HubContext = createContext<HubSession | null>(null);

function createSession(hubUrl: string): HubSession {
  let over = false;
  const route = createHubRoute(hubUrl);
  const api = createApi({ hubUrl: route.address, fetch: hubFetch, language: chosenLanguage });
  const consents = createPhoneConsents(api, () => over);
  api.use(consents.waitForPhone);
  const queryClient = createQueryClient(hubUrl);
  restoreQueries(queryClient, hubUrl);
  const turns = createTurns();
  const refresher = createQueryRefresher(queryClient, turns);
  const readSessionNews = createSessionNews({ api, queryClient, refresher, turns });
  const listeners = new Set<HubListener>();
  const learnRoute = () =>
    unwrap(api.GET('/me')).then((me) => {
      if (!over) route.learn(me);
    }, triedAgainLater);
  const events = createEventsConnection(() => socketUrl(route.address(), eventsPath), {
    onQuiet: route.doubt,
    onReady: (ready) => {
      if (ready.hubId) void learnRoute();
      if (ready.resumed) refresher.startAgain();
      else refresher.refreshAll();
      rememberHeard(hubUrl);
      for (const { onReady } of listeners) onReady(ready);
    },
    onEvent: (event) => {
      forgetDeleted(queryClient, event);
      if (event.type === 'consents.updated') consents.look();
      if (event.type === 'agent.session.updated') readSessionNews(event.data, staleQueries(event));
      else refresher.refresh(staleQueries(event, ownDeviceId(api, queryClient)), restAfter(event));
      for (const { onEvent } of listeners) onEvent(event);
    },
  });
  let connected = false;
  events.subscribe(() => {
    if (connected) rememberHeard(hubUrl);
    connected = events.getStatus() === 'open';
    if (events.getStatus() === 'waiting') route.doubt();
  });
  return {
    hubUrl,
    route,
    api,
    events,
    queryClient,
    listen: (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    watchWay: ({ onLost, onChanged }) => {
      const ends = [
        route.subscribe(onChanged),
        watchNetwork({ onLost: () => (isLoopback(hubUrl) ? undefined : onLost()), onChanged }),
      ];
      return () => ends.forEach((end) => end());
    },
    isOver: () => over,
    begin: () => {
      over = false;
      const stopWatching = route.watch();
      events.start();
      return () => {
        over = true;
        stopWatching();
        events.stop();
        turns.end();
        queryClient.clear();
      };
    },
  };
}

type HubSessionProviderProps = {
  readonly hubUrl: string;
  readonly saves?: boolean;
  readonly children: ReactNode;
};

export function HubSessionProvider({ hubUrl, saves = true, children }: HubSessionProviderProps) {
  const [session] = useState(() => createSession(hubUrl));

  useEffect(() => {
    const end = session.begin();
    const unfollow = followAppLifecycle(session);
    const stopSaving = saves ? keepSaving(session.queryClient) : undefined;
    return () => {
      unfollow();
      stopSaving?.();
      end();
    };
  }, [session, saves]);

  return (
    <HubContext value={session}>
      <QueryClientProvider client={session.queryClient}>{children}</QueryClientProvider>
    </HubContext>
  );
}

export function useHub(): HubSession {
  const session = use(HubContext);
  if (!session) throw new Error('useHub needs a HubSessionProvider above it');
  return session;
}
