import type { ReviewArtifactsInputBody } from '@tsynapse/api';
import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions } from '@/queries/pages';

import { agentKeys } from '../keys';

const atOnce = 50;

export function useArtifacts(sessionId: string, enabled = true) {
  const { api } = useHub();
  return useInfiniteQuery({
    ...pagedQueryOptions({
      queryKey: agentKeys.artifacts(sessionId),
      fetchPage: (cursor, signal) =>
        unwrap(
          api.GET('/agent-sessions/{sessionId}/artifacts', {
            params: { path: { sessionId }, query: { limit: atOnce, cursor } },
            signal,
          }),
        ),
    }),
    enabled,
  });
}

export function useReview() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: agentKeys.reviewArtifacts,
    mutationFn: (body: ReviewArtifactsInputBody) =>
      unwrap(api.PUT('/agent-artifacts/reviewed', { body })),
    onSettled: () => {
      for (const queryKey of [agentKeys.openSessions, agentKeys.sessions]) {
        void queryClient.invalidateQueries({ queryKey });
      }
    },
  });
}
