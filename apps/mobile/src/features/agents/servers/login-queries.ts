import { t } from '@lingui/core/macro';
import type { AgentMcpLogin, AgentProvider } from '@tsynapse/api';
import { noop, useMutation } from '@tanstack/react-query';

import { openWhenAgreed } from '@/components/open-link';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';

import { serversOptions } from './server-queries';

const longestLogin = 65_000;

type Place = Pick<AgentProvider, 'nodeId' | 'name'>;

export function useBeginLogin({ nodeId, name: provider }: Place) {
  const { api } = useHub();
  return useMutation({
    mutationFn: (name: string): Promise<AgentMcpLogin> =>
      unwrap(
        api.POST('/agent-mcp-logins', {
          body: { nodeId, provider, name },
          fetch: hubFetchWithin(longestLogin),
        }),
      ),
    onSuccess: ({ address, host }) => void openWhenAgreed(address, host),
    onError: (error) => showFailure(t`Could not begin the login`, error),
  });
}

export function useFinishLogin(place: Place) {
  const { api, queryClient } = useHub();
  return useMutation({
    mutationFn: ({ loginId, address }: { loginId: string; address: string }) =>
      api.POST('/agent-mcp-logins/{loginId}/answer', {
        params: { path: { loginId } },
        body: { nodeId: place.nodeId, address },
        fetch: hubFetchWithin(longestLogin),
      }),
    onSuccess: () => queryClient.query({ ...serversOptions(api, place), staleTime: 0 }).catch(noop),
  });
}
