import { useEffect } from 'react';
import { AppState, Platform, type AppStateStatus } from 'react-native';

import { useHub } from '@/hub/hub-session';

import type { TerminalConnection } from './terminal-connection';

export function useLifecycle(connection: TerminalConnection) {
  const { listen, watchWay } = useHub();

  useEffect(() => {
    const onAppState = (state: AppStateStatus) => {
      if (Platform.OS === 'web') {
        if (state === 'active') connection.checkNow();
      } else if (state !== 'inactive') {
        connection.setActive(state === 'active');
      }
    };
    const appState = AppState.addEventListener('change', onAppState);
    const stopWatching = watchWay({
      onLost: connection.interrupt,
      onChanged: connection.refresh,
    });
    const stopListening = listen({ onReady: connection.checkNow, onEvent: () => undefined });
    return () => {
      appState.remove();
      stopWatching();
      stopListening();
    };
  }, [connection, listen, watchWay]);
}
