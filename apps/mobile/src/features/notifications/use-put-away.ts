import { useMutation } from '@tanstack/react-query';
import { showToast, timeToAct } from '@tsynapse/ui';
import { useEffect, useRef, useState } from 'react';
import { AppState } from 'react-native';

import { usePendingChanges } from '@/changes/use-pending-changes';
import { waitForHub } from '@/changes/waiting-change';
import { useHub, type HubSession } from '@/hub/hub-session';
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

function without(ids: ReadonlySet<string>, removed: Ids): ReadonlySet<string> {
  return new Set([...ids].filter((id) => !removed.includes(id)));
}

export function notificationRemoval(session: HubSession) {
  const { api, queryClient } = session;
  const lists = { queryKey: notificationKeys.lists };
  const mutationKey = notificationKeys.putAway;
  return waitForHub(session, {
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
    onError: (error) => showFailure('Notification not deleted', error),
    onSettled: () => {
      if (queryClient.isMutating({ mutationKey }) === 1) void queryClient.invalidateQueries(lists);
    },
  });
}

export function usePutAway() {
  const [hidden, setHidden] = useState(none);
  const waiting = useRef(new Map<Ids, Timer>());
  const removals = usePendingChanges<string>(notificationKeys.putAway);
  const away = new Set([...hidden, ...removals.map(({ values }) => values)]);

  const bringBack = (ids: Ids) => setHidden((before) => without(before, ids));

  const { mutate } = useMutation(notificationRemoval(useHub()));

  useEffect(() => {
    const kept = waiting.current;
    const deleteNow = () => {
      for (const [ids, timer] of kept) {
        clearTimeout(timer);
        for (const id of ids) mutate(id);
        setHidden((before) => without(before, ids));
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
    setHidden((before) => new Set([...before, ...ids]));
    const timer = setTimeout(() => {
      waiting.current.delete(ids);
      for (const id of ids) mutate(id);
      bringBack(ids);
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
