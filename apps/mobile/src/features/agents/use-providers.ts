import { t } from '@lingui/core/macro';
import type { AgentProvider, AgentSession } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';

import { agentKeys } from './keys';

const offersLastFor = 5 * 60_000;

type Offer =
  | 'settings'
  | 'room'
  | 'commands'
  | 'files'
  | 'queue'
  | 'auto'
  | 'fork'
  | 'fork_earlier'
  | 'rewind'
  | 'new_folder'
  | 'clone';

export function useProviders(freshFor = 0) {
  const { api } = useHub();
  const query = useQuery({
    queryKey: agentKeys.providers,
    queryFn: ({ signal }) => unwrap(api.GET('/agent-providers', { signal })),
    staleTime: freshFor,
  });
  const { data, error, refetch, isLoading } = query;
  useTellMissing({ data, error, refetch, isLoading, holdsPage: false }, t`what agents can do`);
  return query;
}

type Where = Pick<AgentSession, 'nodeId' | 'provider'>;

export function useProviderAt(
  where: Where | undefined,
  freshFor = offersLastFor,
): AgentProvider | undefined {
  const { data } = useProviders(freshFor);
  return data?.items.find(
    ({ nodeId, name }) => nodeId === where?.nodeId && name === where.provider,
  );
}

export const useSessionProvider = (session: AgentSession, freshFor?: number) =>
  useProviderAt(session, freshFor);

export const useAwaitsOffers = (): boolean => useProviders(offersLastFor).isLoading;

export function isOffered(provider: AgentProvider | undefined, offer: Offer): boolean {
  return provider?.offers?.includes(offer) ?? false;
}
