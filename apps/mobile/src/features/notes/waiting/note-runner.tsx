import type { Note } from '@tsynapse/api';
import { notifyManager, useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';

import { onHubBack } from '@/events/on-hub-back';
import { useHub } from '@/hub/hub-session';
import { withNewest, type Feed } from '@/queries/feed-pages';

import { noteKeys } from '../keys';

import { startNoteSender } from './note-sender';
import { useWaitingStore } from './waiting-store';

export function NoteRunner() {
  const { api, hubUrl, events } = useHub();
  const queryClient = useQueryClient();

  useEffect(() => {
    const sender = startNoteSender({
      api,
      hubUrl,
      onStored: (id, note) => {
        notifyManager.batch(() => {
          queryClient.setQueryData<Feed<Note>>(
            noteKeys.list,
            (feed) => feed && withNewest(feed, note),
          );
          notifyManager.schedule(() => useWaitingStore.getState().settle(id, note.id));
        });
        void queryClient.invalidateQueries({ queryKey: noteKeys.list });
      },
    });
    const unfollow = onHubBack(events, sender.wake);
    const unsubscribe = useWaitingStore.subscribe(sender.wake);
    sender.wake();
    return () => {
      unsubscribe();
      unfollow();
      sender.stop();
    };
  }, [api, hubUrl, events, queryClient]);

  return null;
}
