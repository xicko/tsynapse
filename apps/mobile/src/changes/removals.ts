import { hashKey, type MutationKey, type MutationOptions } from '@tanstack/react-query';
import { showToast, timeToAct } from '@tsynapse/ui';
import { useEffect } from 'react';
import { AppState } from 'react-native';
import { create } from 'zustand';

import { useHub } from '@/hub/hub-session';

import { usePendingChanges } from './use-pending-changes';

type Ids = readonly string[];
export type Removed = string | Ids;

type Hidden = { readonly list: string; readonly ids: Ids };

type RemovalOptions<Data, Variables extends Removed> = MutationOptions<Data, Error, Variables> & {
  readonly mutationKey: MutationKey;
};

export const useHiddenStore = create<{ readonly hidden: readonly Hidden[] }>(() => ({
  hidden: [],
}));

const waiting = new Set<() => void>();

export const idsOf = (removed: Removed): Ids => (typeof removed === 'string' ? [removed] : removed);

const idsIn = (hidden: readonly Hidden[], list: string): Ids =>
  hidden.filter((one) => one.list === list).flatMap(({ ids }) => ids);

export function removeNow(): void {
  for (const begin of [...waiting]) begin();
}

export function useRemoveOnLeaving(): void {
  useEffect(() => {
    const leaving = AppState.addEventListener('change', (state) => {
      if (state === 'background') removeNow();
    });
    return () => {
      leaving.remove();
      removeNow();
    };
  }, []);
}

export function useRemoved(mutationKey: MutationKey): ReadonlySet<string> {
  const hidden = useHiddenStore((state) => state.hidden);
  const pending = usePendingChanges<Removed>(mutationKey);
  return new Set([
    ...idsIn(hidden, hashKey(mutationKey)),
    ...pending.flatMap(({ values }) => idsOf(values)),
  ]);
}

export function withoutRemoved<Item extends { readonly id: string }>(
  items: readonly Item[] | undefined,
  removed: ReadonlySet<string>,
): readonly Item[] | undefined {
  return removed.size > 0 ? items?.filter(({ id }) => !removed.has(id)) : items;
}

export function useRemoval<Data, Variables extends Removed>(
  options: RemovalOptions<Data, Variables>,
) {
  const { queryClient } = useHub();
  return (removed: Variables, title: string) => {
    const one: Hidden = { list: hashKey(options.mutationKey), ids: idsOf(removed) };
    const { hidden } = useHiddenStore.getState();
    const gone = idsIn(hidden, one.list);
    if (one.ids.every((id) => gone.includes(id))) return;

    const bringBack = () =>
      useHiddenStore.setState((state) => ({
        hidden: state.hidden.filter((other) => other !== one),
      }));
    const begin = () => {
      stop();
      const mutation = queryClient.getMutationCache().build(queryClient, options);
      mutation.execute(removed).then(bringBack, bringBack);
    };
    const timer = setTimeout(begin, timeToAct);
    const stop = () => {
      clearTimeout(timer);
      hideToast();
      return waiting.delete(begin);
    };
    const undo = () => {
      if (stop()) bringBack();
    };

    useHiddenStore.setState({ hidden: [...hidden, one] });
    waiting.add(begin);
    const hideToast = showToast({ title, action: { label: 'Undo', onPress: undo } });
  };
}
