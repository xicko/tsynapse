import { t } from '@lingui/core/macro';
import type { ProjectTokenUse } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';
import { use } from 'react';

import { PageIsShown } from '@/events/shown-age';
import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';
import { startOfDay } from '@/time/start-of-day';
import { useNow } from '@/time/use-now';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

const checkInterval = 60_000;

export function useTokenUse(projectId: string): ProjectTokenUse | undefined {
  const { api } = useHub();
  const today = startOfDay(useNow()).toISOString();
  const every = usePollingWithoutEvents(checkInterval);
  const query = useQuery({
    queryKey: agentKeys.tokenUse(today),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-token-use', { params: { query: { today } }, signal })),
    enabled: use(PageIsShown),
    refetchInterval: ({ state }) => (isMissing(state.error) ? false : every),
    retry: false,
  });
  useTellMissing(query, t`tokens of today`);
  return query.data?.items.find((project) => project.projectId === projectId);
}
