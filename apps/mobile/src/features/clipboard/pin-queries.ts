import { t } from '@lingui/core/macro';
import type { Api, Clip } from '@tsynapse/api';
import { useInfiniteQuery, useMutation } from '@tanstack/react-query';

import { useRemoval, useRemoved, withoutRemoved } from '@/changes/removals';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions, withoutItem } from '@/queries/pages';

import { clipKeys } from './keys';

const mostPins = 50;
const forgetAfter = 60_000;

const pinsOptions = (api: Api) =>
  pagedQueryOptions({
    queryKey: clipKeys.pins,
    fetchPage: (cursor, signal) =>
      unwrap(api.GET('/clips/pins', { params: { query: { cursor, limit: mostPins } }, signal })),
  });

export function usePins() {
  const { api } = useHub();
  const removed = useRemoved(clipKeys.unpin);
  const { data, error, refetch, isFetched, isLoading } = useInfiniteQuery({
    ...pinsOptions(api),
    gcTime: forgetAfter,
  });
  return {
    data: withoutRemoved(data, removed),
    error,
    refetch,
    isFetched,
    isLoading,
    isOffered: data !== undefined,
  };
}

export function usePin() {
  const { api, queryClient } = useHub();
  return useMutation({
    gcTime: 0,
    mutationFn: ({ id }: Clip) =>
      unwrap(api.POST('/clips/{clipId}/pin', { params: { path: { clipId: id } } })),
    onError: (error) => showFailure(t`Not pinned`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: clipKeys.pins }),
  });
}

export function useUnpin() {
  const { api, queryClient } = useHub();
  const remove = useRemoval({
    mutationKey: clipKeys.unpin,
    mutationFn: (pinId: string) =>
      ignoreMissing(api.DELETE('/clips/pins/{pinId}', { params: { path: { pinId } } })),
    onSuccess: async (_, pinId) => {
      const { queryKey } = pinsOptions(api);
      await queryClient.cancelQueries({ queryKey });
      queryClient.setQueryData(queryKey, withoutItem(pinId));
    },
    onError: (error) => showFailure(t`Not removed`, error),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: clipKeys.pins }),
  });
  return (pinId: string) => remove(pinId, t`Pin removed`);
}
