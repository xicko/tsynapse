import { focusManager } from '@tanstack/react-query';
import { AppState, Platform, type AppStateStatus } from 'react-native';

import type { EventsConnection } from '@/events/events-connection';

import { watchNetwork } from './network';

export function followAppLifecycle(events: EventsConnection): () => void {
  const onAppState = (state: AppStateStatus) => {
    if (Platform.OS === 'web') {
      if (state === 'active') events.retryNow();
      return;
    }
    focusManager.setFocused(state === 'active');
    if (state === 'active') events.start();
    if (state === 'background') events.stop();
  };
  const appState = AppState.addEventListener('change', onAppState);
  const stopWatching = watchNetwork(events.reconnect);
  return () => {
    appState.remove();
    stopWatching();
  };
}
