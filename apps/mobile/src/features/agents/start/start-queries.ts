import type { StartAgentsInputBody } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';

import { useSleepers } from '@/features/devices/waking/use-sleepers';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { together } from '@/queries/together';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';
import { useProviders } from '../use-providers';

import { startOptions } from './start-options';

export function useStartOptions() {
  const { data, ...query } = together({ nodes: useNodes(), providers: useProviders() });
  const { mayWake } = useSleepers();
  return { ...query, data: data && startOptions(data.nodes, data.providers, mayWake) };
}

type Order = { readonly start: StartAgentsInputBody; readonly key: string };

export function useStart(onStarted: (started: StartAgentsInputBody) => void) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.start,
    mutationFn: ({ start, key }: Order) =>
      unwrap(
        api.POST('/agent-sessions', {
          params: { header: { 'Idempotency-Key': key } },
          body: start,
        }),
      ),
    onSuccess: (_, { start }) => onStarted(start),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: agentKeys.sessions }),
  });
}
