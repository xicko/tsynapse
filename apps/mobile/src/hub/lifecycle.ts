import { focusManager } from '@tanstack/react-query';
import { AppState, Platform, type AppStateStatus } from 'react-native';

import type { EventsConnection } from '@/events/events-connection';

import { isLoopback } from './address';
import { watchNetwork } from './network';
import { watchTailnet } from './tailnet';

type FollowedSession = {
  readonly hubUrl: string;
  readonly events: EventsConnection;
};

export function followAppLifecycle({ hubUrl, events }: FollowedSession): () => void {
  const tailnet = watchTailnet({ onLost: events.interrupt, onBack: events.reconnect });
  const onAppState = (state: AppStateStatus) => {
    if (Platform.OS === 'web') {
      if (state === 'active') events.checkNow();
      return;
    }
    focusManager.setFocused(state === 'active');
    if (state === 'active') {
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
    onChanged: events.reconnect,
  });
  return () => {
    appState.remove();
    tailnet.stop();
    stopWatching();
  };
}
