import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';
import { ownerKey, signFor, type Signed } from '../owner-key/owner-key-queries';

const action = 'agent.dangerous-step';

export function useStepGuard(nodeId: string, publicKey?: string, enabled = true) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.stepGuard(nodeId, publicKey ?? ''),
    queryFn: ({ signal }) =>
      unwrap(
        api.POST('/agent-step-guards/{nodeId}/question', {
          params: { path: { nodeId } },
          body: publicKey ? { publicKey } : {},
          signal,
        }),
      ),
    retry: false,
    enabled,
  });
}

export function useAskGuardAgain(nodeId: string) {
  const queryClient = useQueryClient();
  return () => void queryClient.invalidateQueries({ queryKey: agentKeys.stepGuards(nodeId) });
}

export function useSignStep(approvalId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.signStep(approvalId),
    mutationFn: async (): Promise<Signed> => {
      const key = await ownerKey?.read();
      if (key?.state !== 'there' || !key.publicKey) return { refusal: 'unknown' };
      const { statement } = await unwrap(
        api.POST('/agent-approvals/{approvalId}/question', {
          params: { path: { approvalId } },
          body: { publicKey: key.publicKey },
        }),
      );
      return signFor(queryClient, statement, { action, subject: approvalId });
    },
  });
}
