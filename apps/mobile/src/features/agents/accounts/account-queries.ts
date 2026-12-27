import { ApiError, type AgentAccount, type AgentAccountPlace, type Node } from '@tsynapse/api';
import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useNodes } from '@/features/nodes/nodes-queries';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { withData } from '@/queries/with-data';

import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';

import { ageShown } from './limit-words';

const checkInterval = 60_000;
const listInterval = 15_000;

const isOlderHub = (error: unknown) => error instanceof ApiError && error.status === 404;

function useAccounts() {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.accounts,
    queryFn: ({ signal }) => unwrap(api.GET('/agent-accounts', { signal })),
    refetchInterval: usePollingWithoutEvents(listInterval),
  });
}

export function useAccountCheck(looks: boolean) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: agentKeys.accountCheck,
    queryFn: async ({ signal }) => {
      const { problems } = await unwrap(api.POST('/agent-account-checks', { signal }));
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: agentKeys.accounts }),
        queryClient.invalidateQueries({ queryKey: agentKeys.questionChoices }),
      ]);
      return problems;
    },
    enabled: looks,
    staleTime: checkInterval / 2,
    refetchInterval: (query) => (isOlderHub(query.state.error) ? false : checkInterval),
    retry: false,
  });
}

export function useAccountsPage(looks: boolean) {
  const list = useAccounts();
  const check = useAccountCheck(looks);
  const isTooOld = list.data === undefined && isOlderHub(list.error);
  return {
    query: { ...withData(list, list.data), error: list.error ?? (list.data ? check.error : null) },
    problems: check.data ?? [],
    isTooOld,
    isAsking: check.isFetching,
    ask: () => check.refetch(),
  };
}

function couldBeNewer(accounts: readonly AgentAccount[], nodes: readonly Node[], now: number) {
  const connected = new Set(nodes.filter((node) => node.connected).map(({ id }) => id));
  const isBehind = ({ measuredAt, places }: AgentAccount) =>
    ageShown(measuredAt, now).isOld && places.some(({ nodeId }) => connected.has(nodeId));
  return accounts.length === 0 || accounts.some(isBehind);
}

export function useKnownAccounts(now: number) {
  const list = useAccounts();
  const { data: nodes } = useNodes();
  const looks = Boolean(list.data && nodes && couldBeNewer(list.data.items, nodes, now));
  const { isLoading } = useAccountCheck(looks);
  return { accounts: list, isAsking: isLoading };
}

type Found = { readonly account?: AgentAccount; readonly place?: AgentAccountPlace };

export function useAccountAt(nodeId: string, provider: string, looks: boolean): Found {
  const { data } = useAccounts();
  useAccountCheck(looks);
  const isHere = (place: AgentAccountPlace) =>
    place.nodeId === nodeId && place.provider === provider;
  const account = data?.items.find(({ places }) => places.some(isHere));
  const place = account?.places.find(isHere) ?? data?.without.find(isHere);
  return { ...(account ? { account } : {}), ...(place ? { place } : {}) };
}
