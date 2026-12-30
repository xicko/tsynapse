import { ApiError, type AgentChangedFile, type AgentSession } from '@tsynapse/api';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { use } from 'react';

import { PageIsShown } from '@/events/shown-age';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';
import { isRunning } from '../overview/arrange-sessions';

import { everything, keyOf, queryOf, type Range } from './ranges';

const lookAgainAfter = 15_000;
const olderNode = 'urn:tsynapse:agents:older-node';

export function useTurns(session: AgentSession) {
  const { api } = useHub();
  const { id: sessionId, state } = session;
  return useQuery({
    queryKey: agentKeys.turns(sessionId, state),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/turns', { params: { path: { sessionId } }, signal }),
      ),
    placeholderData: keepPreviousData,
    enabled: use(PageIsShown),
    refetchInterval: isRunning(session) ? lookAgainAfter : false,
    staleTime: 0,
    retry: false,
  });
}

type Watching = { readonly lookAgainAfter: number };

export function useFolderChanges(
  session: AgentSession,
  range: Range = everything,
  watching: Watching = { lookAgainAfter },
) {
  const { api } = useHub();
  const { id: sessionId, state } = session;
  const key = agentKeys.changesWhile(sessionId, state, keyOf(range));
  return useQuery({
    queryKey: key,
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/changes', {
          params: { path: { sessionId }, query: queryOf(range) },
          signal,
        }),
      ),
    placeholderData: (before, query) =>
      query?.queryKey.at(-2) === key.at(-2) ? before : undefined,
    enabled: use(PageIsShown) && !session.question,
    refetchInterval: isRunning(session) ? watching.lookAgainAfter : false,
    staleTime: 0,
    retry: false,
  });
}

export function useFileChange(sessionId: string, file: AgentChangedFile, range: Range) {
  const { api } = useHub();
  const { path, from, version, added, removed } = file;
  return useQuery({
    queryKey: agentKeys.change(
      sessionId,
      path,
      [keyOf(range), version, from, added, removed].join(),
    ),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/changes/file', {
          params: {
            path: { sessionId },
            query: { path, ...(from ? { from } : {}), ...queryOf(range) },
          },
          signal,
        }),
      ),
    placeholderData: keepPreviousData,
    staleTime: Infinity,
    retry: false,
  });
}

export function whoIsOlder(error: unknown): 'hub' | 'computer' | undefined {
  if (!(error instanceof ApiError)) return undefined;
  if (error.problem?.type === olderNode) return 'computer';
  return error.status === 404 || error.status === 405 ? 'hub' : undefined;
}
