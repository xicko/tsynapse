import type { Api } from '@tsynapse/api';
import { useMutation } from '@tanstack/react-query';
import { showToast, timeToAct } from '@tsynapse/ui';
import { useEffect, useRef, useState } from 'react';
import { AppState } from 'react-native';

import { usePendingChanges } from '@/changes/use-pending-changes';
import { waitForHub } from '@/changes/waiting-change';
import { useHub, type HubSession } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { isMissing } from '@/hub/is-missing';
import { showFailure } from '@/hub/show-failure';
import { inParts } from '@/queries/in-parts';
import { withoutItem } from '@/queries/pages';

import { notificationKeys } from './keys';

type Ids = readonly string[];
type Removed = string | Ids;
type Timer = ReturnType<typeof setTimeout>;

const mostAtOnce = 500;

const none: ReadonlySet<string> = new Set();

function titleOf({ length }: Ids): string {
  return length === 1 ? 'Notification deleted' : `${length} notifications deleted`;
}

function without(ids: ReadonlySet<string>, removed: Ids): ReadonlySet<string> {
  return new Set([...ids].filter((id) => !removed.includes(id)));
}

const idsOf = (removed: Removed): Ids => (typeof removed === 'string' ? [removed] : removed);

async function deleteOneByOne(api: Api, ids: Ids): Promise<void> {
  for (const notificationId of ids) {
    await ignoreMissing(
      api.DELETE('/notifications/{notificationId}', { params: { path: { notificationId } } }),
    );
  }
}

async function deleteAll(api: Api, ids: Ids): Promise<void> {
  if (ids.length === 1) {
    await deleteOneByOne(api, ids);
    return;
  }
  try {
    await api.POST('/notification-deletions', { body: { notificationIds: [...ids] } });
  } catch (error) {
    if (!isMissing(error)) throw error;
    await deleteOneByOne(api, ids);
  }
}

export function notificationRemoval(session: HubSession) {
  const { api, queryClient } = session;
  const lists = { queryKey: notificationKeys.lists };
  const mutationKey = notificationKeys.putAway;
  return waitForHub(session, {
    mutationKey,
    scope: { id: mutationKey.join() },
    mutationFn: async (removed: Removed) => {
      for (const ids of inParts(idsOf(removed), mostAtOnce)) await deleteAll(api, ids);
    },
    onSuccess: async (_, removed) => {
      await queryClient.cancelQueries(lists);
      for (const id of idsOf(removed)) queryClient.setQueriesData(lists, withoutItem(id));
    },
    onError: (error, removed) => {
      const { length } = idsOf(removed);
      const what = length === 1 ? 'Notification' : `${length} notifications`;
      showFailure(`${what} not deleted`, error);
    },
    onSettled: () => {
      if (queryClient.isMutating({ mutationKey }) === 1) void queryClient.invalidateQueries(lists);
    },
  });
}

export function usePutAway() {
  const [hidden, setHidden] = useState(none);
  const waiting = useRef(new Map<Ids, Timer>());
  const removals = usePendingChanges<Removed>(notificationKeys.putAway);
  const away = new Set([...hidden, ...removals.flatMap(({ values }) => idsOf(values))]);

  const bringBack = (ids: Ids) => setHidden((before) => without(before, ids));

  const { mutate } = useMutation(notificationRemoval(useHub()));

  useEffect(() => {
    const kept = waiting.current;
    const deleteNow = () => {
      for (const [ids, timer] of kept) {
        clearTimeout(timer);
        mutate(ids);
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

  const putAway = (chosen: Ids, ids: Ids) => {
    setHidden((before) => new Set([...before, ...ids]));
    const timer = setTimeout(() => {
      waiting.current.delete(ids);
      mutate(ids);
      bringBack(ids);
    }, timeToAct);
    waiting.current.set(ids, timer);
    const undo = () => {
      if (!waiting.current.delete(ids)) return;
      clearTimeout(timer);
      bringBack(ids);
    };
    showToast({ title: titleOf(chosen), action: { label: 'Undo', onPress: undo } });
  };

  return { away, putAway };
}
