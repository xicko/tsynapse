import { t } from '@lingui/core/macro';
import type { CreateTagInputBody, Tag, UpdateTagInputBody } from '@tsynapse/api';
import {
  useInfiniteQuery,
  useMutation,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query';

import { useRemoval, useRemoved, withoutRemoved } from '@/changes/removals';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions, withoutItem } from '@/queries/pages';
import { withRows } from '@/queries/with-data';

import { tagKeys } from './keys';

const pageSize = 100;

function refreshTags(queryClient: QueryClient): void {
  void queryClient.invalidateQueries({ queryKey: tagKeys.list });
}

export function useTags() {
  const { api } = useHub();
  const removed = useRemoved(tagKeys.remove);
  const query = useInfiniteQuery(
    pagedQueryOptions({
      queryKey: tagKeys.list,
      fetchPage: (cursor, signal) =>
        unwrap(api.GET('/tags', { params: { query: { limit: pageSize, cursor } }, signal })),
    }),
  );
  return withRows(query, withoutRemoved(query.data, removed));
}

export function useCreateTag() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateTagInputBody) => unwrap(api.POST('/tags', { body })),
    onSettled: () => refreshTags(queryClient),
  });
}

export function useChangeTag(tagId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: UpdateTagInputBody) =>
      unwrap(api.PATCH('/tags/{tagId}', { params: { path: { tagId } }, body })),
    onSettled: () => refreshTags(queryClient),
  });
}

export function useDeleteTag({ id: tagId, name }: Pick<Tag, 'id' | 'name'>) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const remove = useRemoval({
    mutationKey: tagKeys.remove,
    mutationFn: () => ignoreMissing(api.DELETE('/tags/{tagId}', { params: { path: { tagId } } })),
    onSuccess: async () => {
      await queryClient.cancelQueries({ queryKey: tagKeys.list });
      queryClient.setQueriesData({ queryKey: tagKeys.list }, withoutItem(tagId));
    },
    onError: (error) => showFailure(t`${name} was not deleted`, error),
    onSettled: () => refreshTags(queryClient),
  });
  return () => remove(tagId, t`${name} deleted`);
}

export function useForgetTag(): (tagId: string) => void {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return (tagId) => {
    ignoreMissing(api.DELETE('/tags/{tagId}', { params: { path: { tagId } } }))
      .catch((error: unknown) => showFailure(t`The unfinished tag is still in the list`, error))
      .finally(() => refreshTags(queryClient));
  };
}
