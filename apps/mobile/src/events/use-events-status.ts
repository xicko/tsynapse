import { useSyncExternalStore } from 'react';

import { useHub } from '@/hub/hub-session';

import type { EventsStatus } from './events-connection';

export function useEventsStatus(): EventsStatus {
  const { events } = useHub();
  return useSyncExternalStore(events.subscribe, events.getStatus, events.getStatus);
}
