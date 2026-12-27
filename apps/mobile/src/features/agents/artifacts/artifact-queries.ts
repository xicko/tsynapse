import type { ReviewArtifactsInputBody } from '@tsynapse/api';
import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';
import { pagedQueryOptions } from '@/queries/pages';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

const atOnce = 50;
const toReviewAtOnce = 100;
const checkInterval = 30_000;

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

export function useToReview() {
  const { api } = useHub();
  const query = useInfiniteQuery({
    ...pagedQueryOptions({
      queryKey: agentKeys.toReview,
      fetchPage: (cursor, signal) =>
        unwrap(
          api.GET('/agent-artifacts', {
            params: { query: { limit: toReviewAtOnce, cursor } },
            signal,
          }),
        ),
    }),
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
  useTellMissing(query, 'what is to review');
  return query;
}

export function useReview() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: agentKeys.reviewArtifacts,
    mutationFn: (body: ReviewArtifactsInputBody) =>
      unwrap(api.PUT('/agent-artifacts/reviewed', { body })),
    onSettled: () => {
      for (const queryKey of [agentKeys.openSessions, agentKeys.allArtifacts]) {
        void queryClient.invalidateQueries({ queryKey });
      }
    },
  });
}
