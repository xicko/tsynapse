import { createApi, socketUrl, type Api, type HubEvent } from '@tsynapse/api';
import { QueryClientProvider, type QueryClient } from '@tanstack/react-query';
import { createContext, use, useEffect, useState, type ReactNode } from 'react';

import { forgetDeleted, staleQueries } from '@/events/event-queries';
import {
  createEventsConnection,
  type EventsConnection,
  type Ready,
} from '@/events/events-connection';
import { createQueryRefresher } from '@/events/query-refresher';
import { keepSaving, restoreQueries } from '@/saved/saved-queries';

import { hubFetch } from './hub-fetch';
import { rememberHeard } from './last-heard';
import { followAppLifecycle } from './lifecycle';
import { createQueryClient } from './query-client';

type HubListener = {
  readonly onEvent: (event: HubEvent) => void;
  readonly onReady: (ready: Ready) => void;
};

export type HubSession = {
  readonly hubUrl: string;
  readonly api: Api;
  readonly events: EventsConnection;
  readonly queryClient: QueryClient;
  readonly listen: (listener: HubListener) => () => void;
  readonly isOver: () => boolean;
  readonly begin: () => () => void;
};

const HubContext = createContext<HubSession | null>(null);

function createSession(hubUrl: string): HubSession {
  const queryClient = createQueryClient(hubUrl);
  restoreQueries(queryClient, hubUrl);
  const refresher = createQueryRefresher(queryClient);
  const listeners = new Set<HubListener>();
  const events = createEventsConnection(socketUrl(hubUrl, '/events'), {
    onReady: (ready) => {
      if (ready.resumed) void queryClient.invalidateQueries();
      else refresher.refreshAll();
      rememberHeard(hubUrl);
      for (const { onReady } of listeners) onReady(ready);
    },
    onEvent: (event) => {
      forgetDeleted(queryClient, event);
      refresher.refresh(staleQueries(event));
      for (const { onEvent } of listeners) onEvent(event);
    },
  });
  let connected = false;
  let over = false;
  events.subscribe(() => {
    if (connected) rememberHeard(hubUrl);
    connected = events.getStatus() === 'open';
  });
  return {
    hubUrl,
    api: createApi({ hubUrl, fetch: hubFetch }),
    events,
    queryClient,
    listen: (listener) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    isOver: () => over,
    begin: () => {
      over = false;
      events.start();
      return () => {
        over = true;
        events.stop();
        queryClient.clear();
      };
    },
  };
}

type HubSessionProviderProps = {
  readonly hubUrl: string;
  readonly children: ReactNode;
};

export function HubSessionProvider({ hubUrl, children }: HubSessionProviderProps) {
  const [session] = useState(() => createSession(hubUrl));

  useEffect(() => {
    const end = session.begin();
    const unfollow = followAppLifecycle(session);
    const stopSaving = keepSaving(session.queryClient);
    return () => {
      unfollow();
      stopSaving();
      end();
    };
  }, [session]);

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
