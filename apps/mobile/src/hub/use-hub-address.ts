import { useSyncExternalStore } from 'react';

import { useHub } from './hub-session';

export function useHubAddress(): string {
  const { route } = useHub();
  return useSyncExternalStore(route.subscribe, route.address, route.address);
}
