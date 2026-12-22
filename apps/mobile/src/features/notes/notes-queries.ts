import type { Note } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { failureMessage } from '@/hub/failure';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { unwrap } from '@/hub/unwrap';
import { withoutItem, type Page } from '@/queries/pages';
import { useFeed } from '@/queries/use-feed';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { noteKeys } from './keys';

export function useNotes() {
  const { api } = useHub();
  return useFeed<Note>({
    queryKey: noteKeys.list,
    fetchPage: (cursor, signal): Promise<Page<Note>> =>
      unwrap(api.GET('/notes', { params: { query: { cursor } }, signal })),
  });
}

export function useSendNote() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: noteKeys.send,
    mutationFn: (body: string) => unwrap(api.POST('/notes', { body: { body } })),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: noteKeys.list }),
  });
}

export function useDeleteNote(noteId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: noteKeys.remove(noteId),
    mutationFn: () =>
      ignoreMissing(api.DELETE('/notes/{noteId}', { params: { path: { noteId } } })),
    onSuccess: async () => {
      await queryClient.cancelQueries({ queryKey: noteKeys.list });
      queryClient.setQueriesData({ queryKey: noteKeys.list }, withoutItem(noteId));
    },
    onError: (error) =>
      showToast({ title: 'Note not deleted', message: failureMessage(error), tone: 'error' }),
    onSettled: () => void queryClient.invalidateQueries({ queryKey: noteKeys.list }),
  });
}
