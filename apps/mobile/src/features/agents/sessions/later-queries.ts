import { t } from '@lingui/core/macro';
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

const attemptOf = ({ key, writtenAt }: LaterMessage) => `${key} ${writtenAt}`;

function controllerOf(attempt: string): AbortController {
  const controller = sending.get(attempt) ?? new AbortController();
  sending.set(attempt, controller);
  return controller;
}

export const isHubAway = (error: unknown) =>
  isWorthRetrying(error) && !(error instanceof ApiError && error.problem);

function send({ api }: HubSession, later: LaterMessage) {
  const { attached, writtenAt, ...message } = later;
  if (Date.now() - writtenAt > keptFor) {
    const detail = t`The hub did not answer for 24 hours.`;
    throw new ApiError(410, { type: 'about:blank', detail });
  }
  const attachments = attached.flatMap(({ id }) => id ?? []);
  return postMessage(api, { ...message, attachments }, controllerOf(attemptOf(later)).signal);
}

export function laterMessage(session: HubSession) {
  const { queryClient } = session;
  return waitForHub(session, {
    mutationKey: agentKeys.sendLater,
    mutationFn: async (message: LaterMessage) => {
      await send(session, message);
    },
    onError: (error, message) => {
      if (sending.get(attemptOf(message))?.signal.aborted) return;
      const { sessionId, text, attached } = message;
      returnToComposer(session, sessionId, { text, attached });
      showToast({
        title: t`Message not sent`,
        message: t`${{ reason: failureMessage(error) }} It is back in the message field.`,
        tone: 'error',
      });
    },
    onSettled: (_, _error, message) => {
      sending.delete(attemptOf(message));
      for (const queryKey of [agentKeys.session(message.sessionId), agentKeys.sessions]) {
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
    takeBack: (message: LaterMessage) => {
      const { key, text, attached } = message;
      const isIt = (values: unknown) => (values as LaterMessage).key === key;
      if (!forgetChange(queryClient, agentKeys.sendLater, isIt)) return;
      const attempt = attemptOf(message);
      const mayHaveArrived = sending.has(attempt);
      controllerOf(attempt).abort();
      returnToComposer(session, sessionId, { text, attached, sentAs: key });
      if (mayHaveArrived) {
        showToast({
          title: t`The agent may have it already`,
          message: t`Sent again without a change, it arrives only once.`,
          tone: 'warning',
        });
      }
    },
  };
}
