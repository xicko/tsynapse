import type { AgentHelper, Api } from '@tsynapse/api';
import { queryOptions, useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

const helpersAtOnce = 500;
const checkInterval = 5_000;

export type Helpers = {
  readonly revision: number;
  readonly byId: ReadonlyMap<string, AgentHelper>;
};

const noHelpers: Helpers = { revision: 0, byId: new Map() };

type Reader = {
  readonly api: Api;
  readonly sessionId: string;
  readonly signal: AbortSignal;
};

async function readChanged({ api, sessionId, signal }: Reader, known: Helpers): Promise<Helpers> {
  let { revision } = known;
  const byId = new Map(known.byId);
  for (;;) {
    const { items } = await unwrap(
      api.GET('/agent-sessions/{sessionId}/helpers', {
        params: { path: { sessionId }, query: { after: revision, limit: helpersAtOnce } },
        signal,
      }),
    );
    for (const helper of items) byId.set(helper.id, helper);
    if (items.length === 0 && revision === known.revision) return known;
    revision = items.at(-1)?.revision ?? revision;
    if (items.length < helpersAtOnce) return { revision, byId };
  }
}

export function useHelpers(sessionId: string, enabled = true) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const list = queryOptions<Helpers>({ queryKey: agentKeys.helperList(sessionId) });
  return useQuery({
    ...list,
    queryFn: ({ signal }) =>
      readChanged({ api, sessionId, signal }, queryClient.getQueryData(list.queryKey) ?? noHelpers),
    enabled,
    structuralSharing: false,
    refetchOnMount: 'always',
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}

export function useHelper(sessionId: string, helperId: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.helper(sessionId, helperId),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/helpers/{helperId}', {
          params: { path: { sessionId, helperId } },
          signal,
        }),
      ),
    staleTime: Infinity,
  });
}
