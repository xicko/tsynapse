import { t } from '@lingui/core/macro';
import { ApiError, type Clip } from '@tsynapse/api';
import { useInfiniteQuery, useMutation } from '@tanstack/react-query';

import { useRemoval, useRemoved, withoutRemoved } from '@/changes/removals';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions, withoutItem, type Pages } from '@/queries/pages';
import { withRows } from '@/queries/with-data';

import { clipKeys } from './keys';

const inPage = 100;
const forgetAfter = 60_000;
const heldProblem = 'urn:tsynapse:clip-held';

export type SecretKind = 'code' | 'key' | 'password';

type Sent = { readonly text: string; readonly sensitive: boolean };

export function secretKindOf(error: unknown): SecretKind | undefined {
  if (!(error instanceof ApiError) || error.problem?.type !== heldProblem) return undefined;
  const kind = error.problem.errors?.[0]?.message;
  return kind === 'code' || kind === 'key' ? kind : 'password';
}

export function useClips(search: string, withPictures = false) {
  const { api } = useHub();
  const removed = useRemoved(clipKeys.remove);
  const query = useInfiniteQuery({
    ...pagedQueryOptions<Clip>({
      queryKey: clipKeys.list(search, withPictures),
      fetchPage: (cursor, signal) => {
        const query = {
          cursor,
          limit: inPage,
          ...(search ? { search } : {}),
          ...(withPictures ? { pictures: true } : {}),
        };
        return unwrap(api.GET('/clips', { params: { query }, signal }));
      },
    }),
    gcTime: forgetAfter,
  });
  const { isPending, fetchNextPage } = query;
  const shown = withRows(query, withoutRemoved(query.data, removed));
  return { ...shown, isPending, fetchNextPage };
}

export function useSendClip() {
  const { api, queryClient } = useHub();
  return useMutation({
    gcTime: 0,
    mutationFn: (body: Sent) => unwrap(api.POST('/clips', { body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: clipKeys.lists }),
  });
}

export function useDeleteClip() {
  const { api, queryClient } = useHub();
  const remove = useRemoval({
    mutationKey: clipKeys.remove,
    mutationFn: (clipId: string) =>
      ignoreMissing(api.DELETE('/clips/{clipId}', { params: { path: { clipId } } })),
    onSuccess: async (_, clipId) => {
      await queryClient.cancelQueries({ queryKey: clipKeys.lists });
      queryClient.setQueriesData<Pages<Clip>>({ queryKey: clipKeys.lists }, withoutItem(clipId));
    },
    onError: (error) => showFailure(t`Not deleted`, error),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: clipKeys.lists }),
  });
  return (clipId: string, what = t`Copied text`) => remove(clipId, t`${what} deleted`);
}

export function useDeleteClips() {
  const { api, queryClient } = useHub();
  return useMutation({
    mutationFn: () => api.DELETE('/clips'),
    onSuccess: () => queryClient.resetQueries({ queryKey: clipKeys.lists }),
    onError: (error) => showFailure(t`Not deleted`, error),
  });
}
