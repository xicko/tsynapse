import type { AgentProject, AgentSession } from '@tsynapse/api';
import {
  useQuery,
  useQueryClient,
  type MutationKey,
  type QueryClient,
} from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { listedItems, type Pages } from '@/queries/pages';
import { useSingleMutation } from '@/queries/use-single-mutation';

import type { LineComment } from '../changes/comment-store';
import { withComments } from '../changes/comment-text';
import { agentKeys } from '../keys';
import { usePollingWithoutEvents } from '../polling';
import { explainOlderHub } from '../queue/older-hub';
import type { When } from '../queue/when-store';

const checkInterval = 5_000;

function knownSession(queryClient: QueryClient, sessionId: string): AgentSession | undefined {
  const running = queryClient.getQueryData<readonly AgentSession[]>(agentKeys.runningSessions);
  const recent = listedItems(
    queryClient.getQueriesData<Pages<AgentSession>>({ queryKey: agentKeys.recentSessions }),
  );
  const projects = queryClient.getQueryData<readonly AgentProject[] | null>(agentKeys.projectList);
  const managers = (projects ?? []).flatMap(({ manager }) => manager ?? []);
  return [...(running ?? []), ...managers, ...recent].find(({ id }) => id === sessionId);
}

export function useSession(sessionId: string, enabled = true) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: agentKeys.session(sessionId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/agent-sessions/{sessionId}', { params: { path: { sessionId } }, signal })),
    initialData: () => knownSession(queryClient, sessionId),
    initialDataUpdatedAt: 0,
    enabled,
    refetchInterval: usePollingWithoutEvents(checkInterval),
  });
}

type SessionChange<Input> = {
  readonly sessionId: string;
  readonly mutationKey: MutationKey;
  readonly mutationFn: (input: Input) => Promise<unknown>;
  readonly onDone?: (input: Input) => void;
};

export function useSessionChange<Input>({
  sessionId,
  mutationKey,
  mutationFn,
  onDone,
}: SessionChange<Input>) {
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey,
    mutationFn,
    onSuccess: (_, input) => onDone?.(input),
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

export type Outgoing = {
  readonly text: string;
  readonly attachments: readonly string[];
  readonly comments: readonly LineComment[];
  readonly key: string;
  readonly when?: When;
};

export function useSendMessage(sessionId: string, onSent: (sent: Outgoing) => void) {
  const { api } = useHub();
  return useSessionChange({
    sessionId,
    mutationKey: agentKeys.send(sessionId),
    mutationFn: ({ text, attachments, comments, key, when }: Outgoing) => {
      const sent = api.POST('/agent-sessions/{sessionId}/messages', {
        params: { path: { sessionId }, header: { 'Idempotency-Key': key } },
        body: {
          text: withComments(text, comments),
          ...(attachments.length > 0 ? { attachments: [...attachments] } : {}),
          ...(when === 'after_turn' ? { when } : {}),
        },
      });
      return when === 'after_turn' ? sent.catch(explainOlderHub) : sent;
    },
    onDone: onSent,
  });
}

function askAgain(tool: string): string {
  if (tool === 'question') {
    return 'Nobody answered your question in time, so you were stopped. If you still need the answer, ask again and go on from there.';
  }
  if (tool === 'plan') {
    return 'Nobody read your plan in time, so you were stopped. Present the plan again.';
  }
  return `Nobody answered your request to use ${tool} in time, so you were stopped. If you still need it, make the request again and go on from there.`;
}

export function useAskAgain({ id: sessionId, lastSequence }: AgentSession, onAsked?: () => void) {
  const { api } = useHub();
  return useSessionChange({
    sessionId,
    mutationKey: agentKeys.askAgain(sessionId),
    mutationFn: (tool: string) =>
      api.POST('/agent-sessions/{sessionId}/messages', {
        params: {
          path: { sessionId },
          header: { 'Idempotency-Key': `ask-${sessionId}-${lastSequence}` },
        },
        body: { text: askAgain(tool) },
      }),
    ...(onAsked ? { onDone: onAsked } : {}),
  });
}

export function useStopSession(sessionId: string) {
  const { api } = useHub();
  return useSessionChange<undefined>({
    sessionId,
    mutationKey: agentKeys.stop(sessionId),
    mutationFn: () =>
      api.POST('/agent-sessions/{sessionId}/stop', { params: { path: { sessionId } } }),
  });
}

export function useInterruptTurn(sessionId: string) {
  const { api } = useHub();
  return useSessionChange<number>({
    sessionId,
    mutationKey: agentKeys.interrupt(sessionId),
    mutationFn: () =>
      api.POST('/agent-sessions/{sessionId}/interrupt', { params: { path: { sessionId } } }),
  });
}
