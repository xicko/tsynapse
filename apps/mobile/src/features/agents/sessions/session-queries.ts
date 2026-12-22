import { useQuery, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';

import { agentKeys } from '../keys';
import { useSingleMutation } from '../use-single-mutation';
import { usePollingWithoutEvents } from '../polling';

const checkInterval = 5_000;

export function useSession(sessionId: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: agentKeys.session(sessionId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-sessions/{sessionId}', { params: { path: { sessionId } }, signal })),
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}

function useSessionChange<Input>(sessionId: string, change: (input: Input) => Promise<unknown>) {
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationFn: change,
    onSettled: () => {
      for (const queryKey of [
        agentKeys.session(sessionId),
        agentKeys.events(sessionId),
        agentKeys.sessions,
      ]) {
        void queryClient.invalidateQueries({ queryKey });
      }
    },
  });
}

export function useSendMessage(sessionId: string) {
  const { api } = useHub();
  return useSessionChange(sessionId, (text: string) =>
    api.POST('/agent-sessions/{sessionId}/messages', {
      params: { path: { sessionId } },
      body: { text },
    }),
  );
}

export function useStopSession(sessionId: string) {
  const { api } = useHub();
  return useSessionChange<undefined>(sessionId, () =>
    api.POST('/agent-sessions/{sessionId}/stop', { params: { path: { sessionId } } }),
  );
}
