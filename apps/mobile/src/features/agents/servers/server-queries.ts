import { t } from '@lingui/core/macro';
import type { AgentMcpServer, AgentMcpServerList, AgentProvider, Api } from '@tsynapse/api';
import { noop, queryOptions, useMutation, useQuery } from '@tanstack/react-query';

import { usePendingChanges } from '@/changes/use-pending-changes';
import { waitForHub } from '@/changes/waiting-change';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub, type HubSession } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { withData } from '@/queries/with-data';

import { agentKeys } from '../keys';

const longestStart = 45_000;
const saveLimit = 20_000;
const freshFor = 5 * 60_000;

type Place = Pick<AgentProvider, 'nodeId' | 'name'>;

type ServerChoice = Place & { readonly enabled: Readonly<Record<string, boolean>> };

type KnownServer = AgentMcpServer & { readonly turnedOn?: boolean };

type KnownServers = Omit<AgentMcpServerList, 'items'> & { readonly items: readonly KnownServer[] };

export type ShownServer = KnownServer & { readonly unsaved: boolean; readonly waits: boolean };

export type ShownServers = Omit<AgentMcpServerList, 'items'> & {
  readonly items: readonly ShownServer[];
};

export const serversOptions = (api: Api, { nodeId, name }: Place) =>
  queryOptions({
    queryKey: agentKeys.serversOf(nodeId, name),
    queryFn: ({ signal }): Promise<KnownServers> =>
      unwrap(
        api.GET('/agent-mcp-servers', {
          params: { query: { nodeId, provider: name } },
          fetch: hubFetchWithin(longestStart),
          signal,
        }),
      ),
    staleTime: 'static',
    gcTime: freshFor,
    retry: false,
  });

const chosenAs = (server: KnownServer, enabled: boolean) => ({
  enabled,
  turnedOn: enabled && (!server.enabled || server.turnedOn === true),
});

export const isUnseen = ({ state, turnedOn }: KnownServer) => turnedOn === true && state === 'off';

export function useMcpServers(place: Place) {
  const { api } = useHub();
  const query = useQuery(serversOptions(api, place));
  const changes = usePendingChanges<ServerChoice>(agentKeys.chooseServers);
  const chosen = new Map(
    changes
      .filter(({ values }) => values.nodeId === place.nodeId && values.name === place.name)
      .flatMap(({ values, waits }) =>
        Object.entries(values.enabled).map(
          ([name, enabled]) => [name, { enabled, waits }] as const,
        ),
      ),
  );
  const data: ShownServers | undefined = query.data && {
    ...query.data,
    items: query.data.items.map((server) => {
      const change = chosen.get(server.name);
      return {
        ...server,
        ...(change && chosenAs(server, change.enabled)),
        unsaved: change !== undefined,
        waits: change?.waits ?? false,
      };
    }),
  };
  return withData(query, data);
}

export function serverChoice(session: HubSession) {
  const { api, queryClient } = session;
  return waitForHub(session, {
    mutationKey: agentKeys.chooseServers,
    scope: { id: 'agent-mcp-servers' },
    mutationFn: ({ nodeId, name, enabled }: ServerChoice) =>
      api.PATCH('/agent-mcp-servers', {
        params: { query: { nodeId, provider: name } },
        body: { enabled },
        fetch: hubFetchWithin(saveLimit),
      }),
    onSuccess: async (_, { enabled, ...place }) => {
      const options = serversOptions(api, place);
      await queryClient.cancelQueries({ queryKey: options.queryKey });
      const after = queryClient.setQueryData(
        options.queryKey,
        (before) =>
          before && {
            ...before,
            items: before.items.map((server) => ({
              ...server,
              ...chosenAs(server, enabled[server.name] ?? server.enabled),
            })),
          },
      );
      if (after?.items.some(isUnseen)) {
        queryClient.query({ ...options, staleTime: 0 }).catch(noop);
      }
    },
    onError: (error) => showFailure(t`Not saved`, error),
  });
}

export function useChooseServers() {
  return useMutation(serverChoice(useHub()));
}
