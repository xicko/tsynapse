import type { Note } from '@tsynapse/api';
import { useMutation } from '@tanstack/react-query';

import { usePendingChanges } from '@/changes/use-pending-changes';
import { waitForHub } from '@/changes/waiting-change';
import { useHub, type HubSession } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { withoutItem, type Page } from '@/queries/pages';
import { useFeed } from '@/queries/use-feed';

import { noteKeys } from './keys';

export function useNotes() {
  const { api } = useHub();
  return useFeed<Note>({
    queryKey: noteKeys.list,
    fetchPage: (cursor, signal): Promise<Page<Note>> =>
      unwrap(api.GET('/notes', { params: { query: { cursor } }, signal })),
  });
}

export function noteRemoval(session: HubSession) {
  const { api, queryClient } = session;
  return waitForHub(session, {
    mutationKey: noteKeys.remove,
    mutationFn: (noteId: string) =>
      ignoreMissing(api.DELETE('/notes/{noteId}', { params: { path: { noteId } } })),
    onSuccess: async (_, noteId) => {
      await queryClient.cancelQueries({ queryKey: noteKeys.list });
      queryClient.setQueriesData({ queryKey: noteKeys.list }, withoutItem(noteId));
    },
    onError: (error) => showFailure('Note not deleted', error),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: noteKeys.list }),
  });
}

export function useDeleteNote() {
  return useMutation(noteRemoval(useHub())).mutate;
}

export function useRemovedNotes(): ReadonlySet<string> {
  const removals = usePendingChanges<string>(noteKeys.remove);
  return new Set(removals.map(({ values }) => values));
}
