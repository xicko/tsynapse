import type { StartAgentsInputBody } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';

import { useSleepers } from '@/features/devices/waking/use-sleepers';
import { useNodes } from '@/features/nodes/nodes-queries';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';
import { useProviders } from '../use-providers';

import { startOptions } from './start-options';

export function useStartOptions() {
  const nodes = useNodes();
  const providers = useProviders();
  const { mayWake } = useSleepers();
  return {
    data: nodes.data && providers.data && startOptions(nodes.data, providers.data, mayWake),
    error: nodes.error ?? providers.error,
    refetch: () => Promise.all([nodes.refetch(), providers.refetch()]),
  };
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
