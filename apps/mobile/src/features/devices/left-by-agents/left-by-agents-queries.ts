import { t } from '@lingui/core/macro';
import type { Node, RemovedWorktree } from '@tsynapse/api';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';
import { use } from 'react';

import { PageIsShown } from '@/events/shown-age';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';

import { deviceKeys } from '../keys';

import { isMeasuring, nameOf } from './left-by-agents-words';

const lookingLimit = 60_000;
const lastsFor = 60_000;
const whileWeighing = 3_000;

export function useLeftByAgents(nodeId: Node['id'], enabled: boolean) {
  const { api } = useHub();
  return useQuery({
    queryKey: deviceKeys.leftByAgents(nodeId),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-leftovers', {
          params: { query: { nodeId } },
          fetch: hubFetchWithin(lookingLimit),
          signal,
        }),
      ),
    enabled: use(PageIsShown) && enabled,
    staleTime: lastsFor,
    refetchInterval: ({ state }) => (state.data && isMeasuring(state.data) ? whileWeighing : false),
    retry: false,
  });
}

export function useBringBack(nodeId: Node['id'], removed: RemovedWorktree) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const name = nameOf(removed);
  return useMutation({
    mutationKey: deviceKeys.bringBack(nodeId),
    mutationFn: async () => {
      await api.POST('/agent-leftovers/bring-back', {
        body: { nodeId, folder: removed.folder },
        fetch: hubFetchWithin(lookingLimit),
      });
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: deviceKeys.leftByAgents(nodeId) });
      showToast({ title: t`${name} is back`, message: t`Its branch and its files are as before.` });
    },
    onError: (error) => showFailure(t`Could not bring back ${name}`, error),
  });
}
