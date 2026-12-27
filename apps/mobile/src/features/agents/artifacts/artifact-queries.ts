import { t } from '@lingui/core/macro';
import type { AgentArtifact, ReviewArtifactsInputBody } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import {
  useInfiniteQuery,
  useMutation,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { explainOlderHub } from '@/hub/older-hub';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';
import { pagedQueryOptions, type Pages } from '@/queries/pages';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

import type { LibraryChoice } from './artifact-choice';
import { reviewRequests } from './review-requests';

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
  useTellMissing(query, t`what is to review`);
  return query;
}

export function useLibrary({ show, search, kind, projectId }: LibraryChoice, enabled: boolean) {
  const { api } = useHub();
  return useInfiniteQuery({
    ...pagedQueryOptions({
      queryKey: agentKeys.library({ show, search, kind, projectId }),
      fetchPage: (cursor, signal) =>
        unwrap(
          api.GET('/agent-artifacts', {
            params: {
              query: {
                show,
                limit: atOnce,
                cursor,
                ...(search ? { search } : {}),
                ...(kind ? { kind } : {}),
                ...(projectId ? { projectId } : {}),
              },
            },
            signal,
          }),
        ).catch(explainOlderHub),
    }),
    enabled,
  });
}

function loadAgain(queryClient: QueryClient) {
  for (const queryKey of [agentKeys.openSessions, agentKeys.allArtifacts]) {
    void queryClient.invalidateQueries({ queryKey });
  }
}

export function useReview() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: agentKeys.reviewArtifacts,
    mutationFn: (chosen: ReviewArtifactsInputBody) =>
      Promise.all(
        reviewRequests(chosen).map((body) =>
          unwrap(api.PUT('/agent-artifacts/reviewed', { body })),
        ),
      ),
    onSettled: () => loadAgain(queryClient),
  });
}

function withStar({ id, starred }: StarChange) {
  return (list: Pages<AgentArtifact> | undefined): Pages<AgentArtifact> | undefined =>
    list && {
      ...list,
      pages: list.pages.map((page) => ({
        ...page,
        items: page.items.map((item) => (item.id === id ? { ...item, starred } : item)),
      })),
    };
}

type StarChange = { readonly id: string; readonly starred: boolean };

export function useStar() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: agentKeys.starArtifact,
    mutationFn: ({ id, starred }: StarChange) =>
      unwrap(
        api.PATCH('/agent-artifacts/{artifactId}', {
          params: { path: { artifactId: id } },
          body: { starred },
        }),
      ).catch(explainOlderHub),
    onMutate: (change) => {
      queryClient.setQueriesData({ queryKey: agentKeys.allArtifacts }, withStar(change));
    },
    onSuccess: ({ contentId }, { starred }) => {
      if (!starred || contentId) return;
      showToast({
        title: t`Only its name is kept so far`,
        message: t`Its computer did not give the file. Open it later, then the hub keeps it.`,
      });
    },
    onError: (error) => showFailure(t`The star did not change`, error),
    onSettled: () => loadAgain(queryClient),
  });
}
