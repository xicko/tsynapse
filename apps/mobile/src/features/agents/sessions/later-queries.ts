import { ApiError } from '@tsynapse/api';
import { useMutation } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { forgetChange } from '@/changes/saved-changes';
import { usePendingChanges } from '@/changes/use-pending-changes';
import { waitForHub } from '@/changes/waiting-change';
import { failureMessage, isWorthRetrying } from '@/hub/failure';
import { useHub, type HubSession } from '@/hub/hub-session';

import type { Attached } from '../attachments/attachment';
import { agentKeys } from '../keys';
import { returnToComposer } from '../queue/use-composer-draft';

import { postMessage, type MessageRequest } from './message-request';

const keptFor = 24 * 60 * 60_000;

export type LaterMessage = Omit<MessageRequest, 'attachments'> & {
  readonly attached: readonly Attached[];
  readonly writtenAt: number;
};

const sending = new Map<string, AbortController>();

function signalOf(key: string): AbortSignal {
  const controller = sending.get(key) ?? new AbortController();
  sending.set(key, controller);
  return controller.signal;
}

export const isHubAway = (error: unknown) =>
  isWorthRetrying(error) && !(error instanceof ApiError && error.problem);

function send({ api }: HubSession, { attached, writtenAt, ...message }: LaterMessage) {
  if (Date.now() - writtenAt > keptFor) {
    const detail = 'The hub did not answer for 24 hours.';
    throw new ApiError(410, { type: 'about:blank', detail });
  }
  const attachments = attached.flatMap(({ id }) => id ?? []);
  return postMessage(api, { ...message, attachments }, signalOf(message.key));
}

export function laterMessage(session: HubSession) {
  const { queryClient } = session;
  return waitForHub(session, {
    mutationKey: agentKeys.sendLater,
    mutationFn: async (message: LaterMessage) => {
      await send(session, message);
    },
    onError: (error, { key, sessionId, text, attached }) => {
      if (sending.get(key)?.signal.aborted) return;
      returnToComposer(session, sessionId, { text, attached });
      showToast({
        title: 'Message not sent',
        message: `${failureMessage(error)} It is back in the message field.`,
        tone: 'error',
      });
    },
    onSettled: (_, _error, { key, sessionId }) => {
      sending.delete(key);
      for (const queryKey of [agentKeys.session(sessionId), agentKeys.sessions]) {
        void queryClient.invalidateQueries({ queryKey });
      }
    },
  });
}

export function useLaterMessages(sessionId: string) {
  const session = useHub();
  const { queryClient } = session;
  const { mutate } = useMutation({
    ...laterMessage(session),
    scope: { id: `agent-message-${sessionId}` },
  });
  const messages = usePendingChanges<LaterMessage>(agentKeys.sendLater).filter(
    ({ values }) => values.sessionId === sessionId,
  );
  return {
    messages: messages.map(({ values }) => values),
    waits: messages.some(({ waits }) => waits),
    sendLater: (message: Omit<LaterMessage, 'sessionId' | 'writtenAt'>) =>
      mutate({ ...message, sessionId, writtenAt: Date.now() }),
    takeBack: ({ key, text, attached }: LaterMessage) => {
      const isIt = (values: unknown) => (values as LaterMessage).key === key;
      if (!forgetChange(queryClient, agentKeys.sendLater, isIt)) return;
      signalOf(key);
      sending.get(key)?.abort();
      returnToComposer(session, sessionId, { text, attached });
    },
  };
}
