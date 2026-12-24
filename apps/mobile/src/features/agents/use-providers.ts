import type { AgentProvider, AgentSession } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from './keys';

const offersLastFor = 5 * 60_000;

type Offer = 'settings' | 'room' | 'commands' | 'files';

export function useProviders(freshFor = 0) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.providers,
    queryFn: ({ signal }) => unwrap(api.GET('/agent-providers', { signal })),
    staleTime: freshFor,
  });
}

export function useSessionProvider(
  { nodeId, provider }: AgentSession,
  freshFor = offersLastFor,
): AgentProvider | undefined {
  const { data } = useProviders(freshFor);
  return data?.items.find((item) => item.nodeId === nodeId && item.name === provider);
}

export function isOffered(provider: AgentProvider | undefined, offer: Offer): boolean {
  return provider?.offers?.includes(offer) ?? false;
}
