import type { StartAgentsInputBody } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useNodes } from '@/features/nodes/nodes-queries';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';
import { useSingleMutation } from '../use-single-mutation';

import { startOptions } from './start-options';

export function useStartOptions() {
  const { api } = useHub();
  const nodes = useNodes();
  const providers = useQuery({
    queryKey: agentKeys.providers,
    queryFn: ({ signal }) => unwrap(api.GET('/agent-providers', { signal })),
  });
  return {
    data: nodes.data && providers.data && startOptions(nodes.data, providers.data),
    error: nodes.error ?? providers.error,
    refetch: () => Promise.all([nodes.refetch(), providers.refetch()]),
  };
}

export function useStart() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationFn: (start: StartAgentsInputBody) =>
      unwrap(api.POST('/agent-sessions', { body: start })),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: agentKeys.sessions }),
  });
}
