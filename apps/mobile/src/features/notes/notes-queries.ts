import type { Note } from '@tsynapse/api';

import { useRemoval, useRemoved } from '@/changes/removals';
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
  const remove = useRemoval(noteRemoval(useHub()));
  return (noteId: string) => remove(noteId, 'Note deleted');
}

export const useRemovedNotes = () => useRemoved(noteKeys.remove);
