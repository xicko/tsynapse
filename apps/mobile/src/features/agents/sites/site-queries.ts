import { t } from '@lingui/core/macro';
import type { AgentSession, AgentSite } from '@tsynapse/api';
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';
import { useIsFocused } from 'expo-router';

import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { isMissing } from '@/hub/is-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { agentKeys } from '../keys';
import { hasEnded } from '../overview/arrange-sessions';

import { newTab } from './new-tab';

const looksAgainAfter = 20_000;

export function useSites(session: AgentSession): readonly AgentSite[] {
  const { api } = useHub();
  const isSeen = useIsFocused();
  const { id: sessionId, state } = session;
  const runs = !hasEnded(session);
  const query = useQuery({
    queryKey: agentKeys.sitesWhile(sessionId, state),
    queryFn: ({ signal }) =>
      unwrap(
        api.GET('/agent-sessions/{sessionId}/sites', { params: { path: { sessionId } }, signal }),
      ),
    enabled: isSeen && runs,
    placeholderData: keepPreviousData,
    refetchInterval: (asked) => (isMissing(asked.state.error) ? false : looksAgainAfter),
    staleTime: 0,
    retry: false,
  });
  useTellMissing(query, t`local addresses`, runs);
  return runs && query.data ? query.data.items : [];
}

export function useOpenSite(sessionId: string, port: number) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.openSite(sessionId, port),
    mutationFn: async (path: string) => {
      const tab = newTab();
      try {
        const { address } = await unwrap(
          api.POST('/agent-sessions/{sessionId}/sites/{port}/views', {
            params: { path: { sessionId, port } },
            body: { path },
          }),
        );
        await tab.show(address);
      } catch (error) {
        tab.close();
        throw error;
      }
    },
    onError: (error) => showFailure(t`Could not open the page`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: agentKeys.sites(sessionId) }),
  });
}

export function useCloseSite(sessionId: string, port: number) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: agentKeys.closeSite(sessionId, port),
    mutationFn: async () => {
      await ignoreMissing(
        api.DELETE('/agent-sessions/{sessionId}/sites/{port}/views', {
          params: { path: { sessionId, port } },
        }),
      );
    },
    onError: (error) => showFailure(t`Could not close the page`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: agentKeys.sites(sessionId) }),
  });
}
