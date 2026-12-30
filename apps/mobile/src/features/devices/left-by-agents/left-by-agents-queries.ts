import { t } from '@lingui/core/macro';
import type { AgentLeftover, Node, RemovedWorktree } from '@tsynapse/api';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';
import { use } from 'react';

import { PageIsShown } from '@/events/shown-age';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { formatBytes } from '@/features/files/file-facts';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';

import { deviceKeys } from '../keys';

import { isMeasuring, nameOf } from './left-by-agents-words';

const lookingLimit = 60_000;
const deletingLimit = 300_000;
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

export function useClearBuilds(nodeId: Node['id'], left: AgentLeftover) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const name = nameOf(left);
  return useMutation({
    mutationKey: deviceKeys.clearBuilds(nodeId),
    mutationFn: (builds: readonly string[]) =>
      unwrap(
        api.POST('/agent-leftovers/clear-builds', {
          body: { nodeId, folder: left.folder, builds },
          fetch: hubFetchWithin(deletingLimit),
        }),
      ),
    onSuccess: ({ sizeBytes }) => {
      const size = formatBytes(sizeBytes);
      showToast({
        title: t`${size} is free again`,
        message: t`The build folders of ${name} are deleted.`,
      });
    },
    onError: (error) => showFailure(t`Could not delete the build folders of ${name}`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: deviceKeys.leftByAgents(nodeId) }),
  });
}
