import type { CreateTagInputBody, Tag, UpdateTagInputBody } from '@tsynapse/api';
import {
  useInfiniteQuery,
  useMutation,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions, withoutItem } from '@/queries/pages';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { tagKeys } from './keys';

const pageSize = 100;

function refreshTags(queryClient: QueryClient): void {
  void queryClient.invalidateQueries({ queryKey: tagKeys.list });
}

export function useTags() {
  const { api } = useHub();
  return useInfiniteQuery(
    pagedQueryOptions({
      queryKey: tagKeys.list,
      fetchPage: (cursor, signal) =>
        unwrap(api.GET('/tags', { params: { query: { limit: pageSize, cursor } }, signal })),
    }),
  );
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
  return useSingleMutation({
    mutationKey: tagKeys.remove(tagId),
    mutationFn: () => ignoreMissing(api.DELETE('/tags/{tagId}', { params: { path: { tagId } } })),
    onSuccess: async () => {
      await queryClient.cancelQueries({ queryKey: tagKeys.list });
      queryClient.setQueriesData({ queryKey: tagKeys.list }, withoutItem(tagId));
      showToast({ title: `${name} deleted` });
    },
    onError: (error) => showFailure(`${name} was not deleted`, error),
    onSettled: () => refreshTags(queryClient),
  });
}

export function useForgetTag(): (tagId: string) => void {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return (tagId) => {
    ignoreMissing(api.DELETE('/tags/{tagId}', { params: { path: { tagId } } }))
      .catch((error: unknown) => showFailure('The unfinished tag is still in the list', error))
      .finally(() => refreshTags(queryClient));
  };
}
