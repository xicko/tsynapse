import { t } from '@lingui/core/macro';
import type { AgentSession, OwnerQuestion } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { tsynapseNative } from 'tsynapse-native';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useLockStore } from '@/lock/lock-store';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';
import { useSessionChange } from '../sessions/session-queries';

export const { ownerKey } = tsynapseNative;

const action = 'agent.without-checks';
const ownerKeyKey = ['owner-key'] as const;

export type Statement = NonNullable<OwnerQuestion['statement']>;
export type Outcome = 'allowed' | 'cancelled' | 'blocked' | 'invalid' | 'unknown' | 'foreign';

export function useOwnerKey() {
  return useQuery({
    queryKey: ownerKeyKey,
    queryFn: () => ownerKey?.read() ?? null,
    networkMode: 'always',
    staleTime: 0,
    refetchOnWindowFocus: 'always',
  });
}

export function useCreateKey() {
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: [...ownerKeyKey, 'create'],
    mutationFn: () => ownerKey?.create() ?? Promise.resolve(null),
    networkMode: 'always',
    onSettled: () => queryClient.invalidateQueries({ queryKey: ownerKeyKey }),
  });
}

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

async function sign(statement: Statement) {
  if (!ownerKey) return { outcome: 'invalid', signature: null } as const;
  const { ask, answered } = useLockStore.getState();
  ask();
  let recognised = false;
  try {
    const signed = await ownerKey.sign(statement, t`Cancel`);
    recognised = signed.outcome === 'signed';
    return signed;
  } finally {
    answered(recognised);
  }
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
    mutationFn: async (): Promise<Outcome> => {
      const { statement } = await askTheComputer(api, sessionId, publicKey);
      if (!statement) {
        await queryClient.invalidateQueries({ queryKey: agentKeys.everything(sessionId) });
        return 'unknown';
      }
      if (statement.action !== action || statement.subject !== sessionId) return 'foreign';
      if (!isAsShown(statement, shown)) return 'foreign';
      const { outcome, signature } = await sign(statement);
      if (outcome === 'invalid') await queryClient.invalidateQueries({ queryKey: ownerKeyKey });
      if (outcome !== 'signed' || !signature) return outcome === 'signed' ? 'invalid' : outcome;
      await api.POST('/agent-sessions/{sessionId}/without-checks', {
        params: { path: { sessionId } },
        body: { signature },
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
