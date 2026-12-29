import { t } from '@lingui/core/macro';
import type { OwnerQuestion } from '@tsynapse/api';
import { useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query';
import { tsynapseNative } from 'tsynapse-native';

import { useLockStore } from '@/lock/lock-store';
import { useSingleMutation } from '@/queries/use-single-mutation';

export const { ownerKey } = tsynapseNative;

const ownerKeyKey = ['owner-key'] as const;

export type Statement = NonNullable<OwnerQuestion['statement']>;
export type Refusal = 'cancelled' | 'blocked' | 'invalid' | 'unknown' | 'foreign';
export type Signed = { readonly signature: string } | { readonly refusal: Refusal };

export const refusals: Readonly<Partial<Record<Refusal, string>>> = {
  blocked: t`The fingerprint reader is locked. Unlock the phone with its PIN, then try again.`,
  invalid: t`This key no longer counts. Create a new one.`,
  foreign: t`The computer asked for something else, so nothing was signed.`,
};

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

async function askForFinger(statement: Statement) {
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

type Wanted = Pick<Statement, 'action' | 'subject'>;

export async function signFor(
  queryClient: QueryClient,
  statement: Statement | undefined,
  wanted: Wanted,
): Promise<Signed> {
  if (!statement) return { refusal: 'unknown' };
  if (statement.action !== wanted.action || statement.subject !== wanted.subject) {
    return { refusal: 'foreign' };
  }
  const { outcome, signature } = await askForFinger(statement);
  if (outcome === 'signed' && signature) return { signature };
  if (outcome === 'cancelled' || outcome === 'blocked') return { refusal: outcome };
  await queryClient.invalidateQueries({ queryKey: ownerKeyKey });
  return { refusal: 'invalid' };
}
