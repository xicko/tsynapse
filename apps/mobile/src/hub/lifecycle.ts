import { focusManager, type QueryClient } from '@tanstack/react-query';
import { AppState, Platform, type AppStateStatus } from 'react-native';

import type { EventsConnection } from '@/events/events-connection';

import { isLoopback } from './address';
import { watchNetwork } from './network';
import { watchTailnet } from './tailnet';

const socketPatience = 3_000;

type FollowedSession = {
  readonly hubUrl: string;
  readonly events: EventsConnection;
  readonly queryClient: QueryClient;
};

export function followAppLifecycle({ hubUrl, events, queryClient }: FollowedSession): () => void {
  const tailnet = watchTailnet({ onLost: events.interrupt, onBack: events.reconnect });
  let withoutSocket: ReturnType<typeof setTimeout> | undefined;
  const readWithoutSocket = () => {
    if (events.getStatus() !== 'open')
      void queryClient.refetchQueries({ type: 'active', stale: true });
  };
  const onAppState = (state: AppStateStatus) => {
    if (Platform.OS === 'web') {
      if (state === 'active') events.checkNow();
      return;
    }
    focusManager.setFocused(state === 'active');
    clearTimeout(withoutSocket);
    if (state === 'active') {
      withoutSocket = setTimeout(readWithoutSocket, socketPatience);
      events.start();
      tailnet.cameToFront();
    }
    if (state === 'background') events.stop();
  };
  const appState = AppState.addEventListener('change', onAppState);
  const stopWatching = watchNetwork({
    onLost: () => {
      if (!isLoopback(hubUrl)) events.interrupt();
    },
    onChanged: () => {
      tailnet.networkChanged();
      events.reconnect();
    },
  });
  return () => {
    clearTimeout(withoutSocket);
    appState.remove();
    tailnet.stop();
    stopWatching();
  };
}
