import { plural } from '@lingui/core/macro';
import type { Api } from '@tsynapse/api';

import { idsOf, useRemoval, useRemoved, type Removed } from '@/changes/removals';
import { waitForHub } from '@/changes/waiting-change';
import { useHub, type HubSession } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { isMissing } from '@/hub/is-missing';
import { showFailure } from '@/hub/show-failure';
import { inParts } from '@/queries/in-parts';
import { withoutItem } from '@/queries/pages';

import { notificationKeys } from './keys';

type Ids = readonly string[];

const mostAtOnce = 500;

function titleOf({ length: count }: Ids): string {
  return plural(count, {
    1: 'Notification deleted',
    one: '# notification deleted',
    other: '# notifications deleted',
  });
}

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
      const title = plural(
        { count: idsOf(removed).length },
        {
          1: 'Notification not deleted',
          one: '# notification not deleted',
          other: '# notifications not deleted',
        },
      );
      showFailure(title, error);
    },
    onSettled: () => {
      if (queryClient.isMutating({ mutationKey }) === 1) void queryClient.invalidateQueries(lists);
    },
  });
}

export const useAway = () => useRemoved(notificationKeys.putAway);

export function usePutAway() {
  const session = useHub();
  const remove = useRemoval(notificationRemoval(session));
  return (chosen: Ids, ids: Ids) => remove(ids, titleOf(chosen));
}
