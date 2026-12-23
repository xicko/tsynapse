import { useMutationState, type Mutation, type MutationKey } from '@tanstack/react-query';

import { useOffline } from '@/hub/use-offline';

export type PendingChange<Variables> = {
  readonly values: Variables;
  readonly waits: boolean;
};

export function isKept({ meta, state }: Mutation): boolean {
  return meta?.waitsForHub === true && state.status === 'pending';
}

function useHubAnswersNothing(): boolean {
  const failing = useMutationState({
    filters: { predicate: (mutation) => isKept(mutation) && mutation.state.failureCount > 0 },
    select: () => true,
  });
  return useOffline() || failing.length > 0;
}

export function usePendingChanges<Variables>(
  mutationKey: MutationKey,
): readonly PendingChange<Variables>[] {
  const away = useHubAnswersNothing();
  return useMutationState({
    filters: { mutationKey, status: 'pending' },
    select: (mutation) => ({
      values: mutation.state.variables as Variables,
      kept: isKept(mutation),
    }),
  }).map(({ values, kept }) => ({ values, waits: away && kept }));
}

export function useWaitingChanges(): number {
  const kept = useMutationState({ filters: { predicate: isKept }, select: () => true });
  return useHubAnswersNothing() ? kept.length : 0;
}
