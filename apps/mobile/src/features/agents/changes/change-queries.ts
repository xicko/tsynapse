import { ApiError, type AgentChangedFile, type AgentSession } from '@tsynapse/api';
import { keepPreviousData, useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';
import { isRunning } from '../overview/arrange-sessions';

const lookAgainAfter = 15_000;
const olderNode = 'urn:tsynapse:agents:older-node';

export function useFolderChanges(session: AgentSession) {
  const { api } = useHub();
  const { id: sessionId, state } = session;
  return useQuery({
    queryKey: agentKeys.changesWhile(sessionId, state),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/changes', { params: { path: { sessionId } }, signal }),
      ),
    placeholderData: keepPreviousData,
    refetchInterval: isRunning(session) ? lookAgainAfter : false,
    retry: false,
  });
}

export function useFileChange(sessionId: string, file: AgentChangedFile) {
  const { api } = useHub();
  const { path, from, version, added, removed } = file;
  return useQuery({
    queryKey: agentKeys.change(sessionId, path, [version, from, added, removed].join()),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/changes/file', {
          params: { path: { sessionId }, query: { path, ...(from ? { from } : {}) } },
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
