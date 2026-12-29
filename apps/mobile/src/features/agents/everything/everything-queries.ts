import type { AgentSession } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';
import { signFor, type Refusal, type Statement } from '../owner-key/owner-key-queries';
import { useSessionChange } from '../sessions/session-queries';

const action = 'agent.without-checks';

function askTheComputer(api: ReturnType<typeof useHub>['api'], sessionId: string, key: string) {
  return unwrap(
    api.POST('/agent-sessions/{sessionId}/without-checks/question', {
      params: { path: { sessionId } },
      body: { publicKey: key },
    }),
  );
}

export function useQuestion(sessionId: string, publicKey: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.everythingQuestion(sessionId, publicKey),
    queryFn: () => askTheComputer(api, sessionId, publicKey),
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
}

function isAsShown(statement: Statement, shown: Statement): boolean {
  return (['about', 'computer', 'computerName'] as const).every(
    (part) => statement[part] === shown[part],
  );
}

export function useAllowEverything(sessionId: string, publicKey: string, shown: Statement) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSessionChange({
    sessionId,
    mutationKey: agentKeys.everything(sessionId),
    mutationFn: async (): Promise<Refusal | 'allowed'> => {
      const { statement } = await askTheComputer(api, sessionId, publicKey);
      if (statement && !isAsShown(statement, shown)) return 'foreign';
      const signed = await signFor(queryClient, statement, { action, subject: sessionId });
      if ('refusal' in signed) {
        if (signed.refusal === 'unknown') {
          await queryClient.invalidateQueries({ queryKey: agentKeys.everything(sessionId) });
        }
        return signed.refusal;
      }
      await api.POST('/agent-sessions/{sessionId}/without-checks', {
        params: { path: { sessionId } },
        body: signed,
      });
      return 'allowed';
    },
  });
}

export function useAskAgainFirst({ id: sessionId }: AgentSession) {
  const { api } = useHub();
  return useSessionChange({
    sessionId,
    mutationKey: agentKeys.everything(sessionId),
    mutationFn: () =>
      api.DELETE('/agent-sessions/{sessionId}/without-checks', {
        params: { path: { sessionId } },
      }),
  });
}
