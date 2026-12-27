import { t } from '@lingui/core/macro';
import type { ProblemList } from '@tsynapse/api';
import { useMutation, useQuery } from '@tanstack/react-query';

import { usePendingChanges } from '@/changes/use-pending-changes';
import { waitForHub } from '@/changes/waiting-change';
import { useHub, type HubSession } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';

import { problemKeys } from './keys';

type MuteChange = { readonly kind: string; readonly label: string; readonly muted: boolean };

const olderHub: ProblemList = { items: [], kinds: [] };

export function useProblems() {
  const { api } = useHub();
  const query = useQuery({
    queryKey: problemKeys.list,
    queryFn: async ({ signal }): Promise<ProblemList> => {
      try {
        return await unwrap(api.GET('/problems', { signal }));
      } catch (error) {
        if (isMissing(error)) return olderHub;
        throw error;
      }
    },
  });
  const changes = usePendingChanges<MuteChange>(problemKeys.mute);
  const unsaved = new Map(changes.map(({ values }) => [values.kind, values.muted]));
  const withChange = <Item extends { readonly kind: string; readonly muted: boolean }>(
    item: Item,
  ): Item => ({ ...item, muted: unsaved.get(item.kind) ?? item.muted });
  return {
    query,
    problems: query.data?.items.map(withChange) ?? [],
    kinds: query.data?.kinds.map(withChange) ?? [],
    unsaved,
    waits: changes.some(({ waits }) => waits),
  };
}

export function useTellProblems() {
  const found = useProblems();
  useTellMissing(found.query, t`what needs attention`);
  return found;
}

export function muteChange(session: HubSession) {
  const { api, queryClient } = session;
  return waitForHub(session, {
    mutationKey: problemKeys.mute,
    scope: { id: 'problem-kinds' },
    mutationFn: ({ kind, muted }: MuteChange) =>
      unwrap(api.PATCH('/problem-kinds/{kind}', { params: { path: { kind } }, body: { muted } })),
    onError: (error, { label }) => showFailure(t`“${label}” was not changed`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: problemKeys.list }),
  });
}

export function useMute() {
  return useMutation(muteChange(useHub())).mutate;
}
