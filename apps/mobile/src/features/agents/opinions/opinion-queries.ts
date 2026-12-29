import { t } from '@lingui/core/macro';
import type { AgentOpinion, AgentSession, Api } from '@tsynapse/api';
import { queryOptions, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';
import { sessionOptions } from '../sessions/session-options';

const checkInterval = 5_000;
const choicesLastFor = 30_000;
const none: readonly AgentOpinion[] = [];

export type Subject = {
  readonly sequence?: number;
  readonly approvalId?: string;
  readonly changes?: true;
};

export type Judged = { readonly sessionId: string; readonly about: Subject };

const opinionsOptions = (api: Api, sessionId: string) =>
  queryOptions({
    queryKey: agentKeys.opinions(sessionId),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/opinions', {
          params: { path: { sessionId } },
          signal,
        }),
      ),
  });

export function useOpinions({ id, opinions = 0 }: AgentSession): readonly AgentOpinion[] {
  const { api } = useHub();
  const hasOpinions = opinions > 0;
  const query = useQuery({
    ...opinionsOptions(api, id),
    enabled: hasOpinions,
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
  useTellMissing(query, t`second opinions`, hasOpinions);
  return hasOpinions ? (query.data?.items ?? none) : none;
}

export function useOpinionChoices({ sessionId, about }: Judged, enabled: boolean) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.opinionChoices(sessionId, about),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/opinion-choices', {
          params: { path: { sessionId }, query: about },
          signal,
        }),
      ),
    enabled,
    gcTime: choicesLastFor,
  });
}

type Asked = { readonly provider: string; readonly key: string };

export function useAskOpinion({ sessionId, about }: Judged) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.askOpinion(sessionId),
    mutationFn: ({ provider, key }: Asked) =>
      unwrap(
        api.POST('/agent-sessions/{sessionId}/opinions', {
          params: { path: { sessionId }, header: { 'Idempotency-Key': key } },
          body: { provider, ...about },
        }),
      ),
    onSuccess: (made) => {
      queryClient.setQueryData(opinionsOptions(api, sessionId).queryKey, (known) => ({
        items: [
          made,
          ...(known?.items ?? none).filter((other) => other.sessionId !== made.sessionId),
        ],
      }));
      queryClient.setQueryData(
        sessionOptions(api, sessionId).queryKey,
        (known) => known && { ...known, opinions: (known.opinions ?? 0) + 1 },
      );
    },
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: agentKeys.session(sessionId) });
    },
  });
}
