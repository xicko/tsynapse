import { t } from '@lingui/core/macro';
import { useQuery, type QueryClient } from '@tanstack/react-query';
import type { Api, Note } from '@tsynapse/api';

import { useRemoval, useRemoved } from '@/changes/removals';
import { waitForHub } from '@/changes/waiting-change';
import { useHub, type HubSession } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { withoutItem, type Page } from '@/queries/pages';
import { feedOptions, useFeed } from '@/queries/use-feed';
import { useItemsOf } from '@/queries/items-of';

import { noteKeys } from './keys';

const feeds = [noteKeys.list, noteKeys.direct];

export const notesOptions = (api: Api, withDevice?: string) =>
  feedOptions({
    queryKey: withDevice === undefined ? noteKeys.list : noteKeys.with(withDevice),
    fetchPage: (cursor, signal): Promise<Page<Note>> =>
      unwrap(api.GET('/notes', { params: { query: { cursor, with: withDevice } }, signal })),
  });

export function useNotes(withDevice?: string) {
  const { api } = useHub();
  return useFeed(notesOptions(api, withDevice));
}

export function useNewestNote() {
  const { api } = useHub();
  return useQuery({
    queryKey: noteKeys.newest,
    queryFn: ({ signal }) => unwrap(api.GET('/notes', { params: { query: { limit: 1 } }, signal })),
    select: ({ items }) => items[0],
  });
}

export function useChats() {
  const { api } = useHub();
  return useQuery({
    queryKey: noteKeys.chats,
    queryFn: ({ signal }) => unwrap(api.GET('/chats', { signal })),
    select: ({ items }) => items,
  });
}

export function useHasChat(): (deviceId: string) => boolean {
  const chats = useItemsOf(useChats(), t`chats with one device`);
  return (wanted) => chats.some(({ deviceId }) => deviceId === wanted);
}

export function refreshNotes(queryClient: QueryClient): void {
  for (const queryKey of [...feeds, noteKeys.newest, noteKeys.chats]) {
    void queryClient.invalidateQueries({ queryKey });
  }
}

export function noteRemoval(session: HubSession) {
  const { api, queryClient } = session;
  return waitForHub(session, {
    mutationKey: noteKeys.remove,
    mutationFn: (noteId: string) =>
      ignoreMissing(api.DELETE('/notes/{noteId}', { params: { path: { noteId } } })),
    onSuccess: async (_, noteId) => {
      for (const queryKey of feeds) {
        await queryClient.cancelQueries({ queryKey });
        queryClient.setQueriesData({ queryKey }, withoutItem(noteId));
      }
    },
    onError: (error) => showFailure(t`Message not deleted`, error),
    onSettled: () => refreshNotes(queryClient),
  });
}

export function useDeleteNote() {
  const remove = useRemoval(noteRemoval(useHub()));
  return (noteId: string) => remove(noteId, t`Message deleted`);
}

export const useRemovedNotes = () => useRemoved(noteKeys.remove);
