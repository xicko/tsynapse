import type { WithheldCapability } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { nodeKeys } from './keys';

type Capability = WithheldCapability['capability'];

export function useTrust(nodeId: string, capability: Capability) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const path = { params: { path: { nodeId, capability } } };
  return useSingleMutation({
    mutationKey: nodeKeys.trust(nodeId, capability),
    mutationFn: async (allowed: boolean) => {
      if (allowed) await api.PUT('/nodes/{nodeId}/trust/{capability}', path);
      else await ignoreMissing(api.DELETE('/nodes/{nodeId}/trust/{capability}', path));
    },
    onError: (error, allowed) => showFailure(allowed ? 'Not allowed' : 'Not taken back', error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: nodeKeys.list }),
  });
}
