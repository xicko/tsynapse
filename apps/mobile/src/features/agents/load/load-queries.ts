import { useQuery } from '@tanstack/react-query';
import { useIsFocused } from 'expo-router';

import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';
import { useAppVisible } from '../sessions/use-app-visible';

export const listLookInterval = 10_000;

type Look = { readonly every: number; readonly nodeId?: string; readonly enabled?: boolean };

export function useAgentLoad({ every, nodeId, enabled = true }: Look) {
  const { api } = useHub();
  const isVisible = useAppVisible();
  const looks = useIsFocused() && isVisible && enabled;
  return useQuery({
    queryKey: agentKeys.loadOf(nodeId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-load', { params: { query: nodeId ? { nodeId } : {} }, signal })),
    enabled: looks,
    refetchInterval: (query) => (isMissing(query.state.error) ? false : every),
    retry: false,
  });
}
