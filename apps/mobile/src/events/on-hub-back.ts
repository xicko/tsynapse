import { onlineManager } from '@tanstack/react-query';
import { AppState } from 'react-native';

import type { EventsConnection } from './events-connection';

export function onHubBack(events: EventsConnection, goOn: () => void): () => void {
  const ends = [
    events.subscribe(() => {
      if (events.getStatus() === 'open') goOn();
    }),
    onlineManager.subscribe((online) => {
      if (online) goOn();
    }),
  ];
  const appState = AppState.addEventListener('change', (state) => {
    if (state === 'active') goOn();
  });
  return () => {
    appState.remove();
    for (const end of ends) end();
  };
}
