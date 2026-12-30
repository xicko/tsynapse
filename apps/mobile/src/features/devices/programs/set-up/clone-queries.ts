import { t } from '@lingui/core/macro';
import type { Api, CloneProjectsInputBody } from '@tsynapse/api';
import { queryOptions, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { use } from 'react';

import { agentKeys } from '@/features/agents/keys';
import { usePollingWithoutEvents } from '@/features/agents/polling';
import { PageIsShown } from '@/events/shown-age';
import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';

const listInterval = 5_000;

const clonesOptions = (api: Api) =>
  queryOptions({
    queryKey: agentKeys.clones,
    queryFn: ({ signal }) => unwrap(api.GET('/agent-clones', { signal })),
  });

export function useClones() {
  const { api } = useHub();
  const interval = usePollingWithoutEvents(listInterval);
  const query = useQuery({
    ...clonesOptions(api),
    enabled: use(PageIsShown),
    select: ({ items }) => items,
    refetchInterval: ({ state }) => (isMissing(state.error) ? false : interval),
  });
  useTellMissing(query, t`which projects are cloned`);
  return query;
}

export function useCloneProjects() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: CloneProjectsInputBody) => unwrap(api.POST('/agent-clones', { body })),
    onSuccess: (list) => queryClient.setQueryData(clonesOptions(api).queryKey, list),
    onError: (error) => showFailure(t`Could not clone the projects`, error),
  });
}
