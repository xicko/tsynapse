import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

const checkInterval = 15_000;

export function useMorning() {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.morning,
    queryFn: ({ signal }) => unwrap(api.GET('/agent-morning', { signal })),
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}
