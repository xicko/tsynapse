import { useMutation, useQueryClient } from '@tanstack/react-query';
import { showToast, timeToAct } from '@tsynapse/ui';
import { useEffect, useRef, useState } from 'react';
import { AppState } from 'react-native';

import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { withoutItem } from '@/queries/pages';

import { notificationKeys } from './keys';

type Ids = readonly string[];
type Timer = ReturnType<typeof setTimeout>;

const none: ReadonlySet<string> = new Set();

function titleOf({ length }: Ids): string {
  return length === 1 ? 'Notification deleted' : `${length} notifications deleted`;
}

export function usePutAway() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const [away, setAway] = useState(none);
  const waiting = useRef(new Map<Ids, Timer>());
  const lists = { queryKey: notificationKeys.lists };
  const mutationKey = notificationKeys.putAway;

  const bringBack = (ids: Ids) =>
    setAway((before) => new Set([...before].filter((id) => !ids.includes(id))));

  const { mutate } = useMutation({
    mutationKey,
    scope: { id: mutationKey.join() },
    mutationFn: (notificationId: string) =>
      ignoreMissing(
        api.DELETE('/notifications/{notificationId}', { params: { path: { notificationId } } }),
      ),
    onSuccess: async (_, id) => {
      await queryClient.cancelQueries(lists);
      queryClient.setQueriesData(lists, withoutItem(id));
    },
    onError: (error, id) => {
      bringBack([id]);
      showFailure('Notification not deleted', error);
    },
    onSettled: () => {
      if (queryClient.isMutating({ mutationKey }) === 1) void queryClient.invalidateQueries(lists);
    },
  });

  useEffect(() => {
    const kept = waiting.current;
    const deleteNow = () => {
      for (const [ids, timer] of kept) {
        clearTimeout(timer);
        for (const id of ids) mutate(id);
      }
      kept.clear();
    };
    const leaving = AppState.addEventListener('change', (state) => {
      if (state === 'background') deleteNow();
    });
    return () => {
      leaving.remove();
      deleteNow();
    };
  }, [mutate]);

  const putAway = (ids: Ids) => {
    setAway((before) => new Set([...before, ...ids]));
    const timer = setTimeout(() => {
      waiting.current.delete(ids);
      for (const id of ids) mutate(id);
    }, timeToAct);
    waiting.current.set(ids, timer);
    const undo = () => {
      if (!waiting.current.delete(ids)) return;
      clearTimeout(timer);
      bringBack(ids);
    };
    showToast({ title: titleOf(ids), action: { label: 'Undo', onPress: undo } });
  };

  return { away, putAway };
}
