import { useTailnetStore } from '@/hub/tailnet';
import { useOffline } from '@/hub/use-offline';

import { useHubMissing } from './connection-watch';
import { useEventsStatus } from './use-events-status';

export type Reach = 'ok' | 'no-network' | 'no-tailnet' | 'no-hub';

export function useReach(): Reach {
  const connected = useEventsStatus() === 'open';
  const offline = useOffline();
  const tailnet = useTailnetStore(({ state }) => state);
  const missing = useHubMissing();
  if (connected) return 'ok';
  if (offline) return 'no-network';
  if (tailnet !== 'ok') return 'no-tailnet';
  return missing ? 'no-hub' : 'ok';
}
