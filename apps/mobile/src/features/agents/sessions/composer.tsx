import type { AgentSession } from '@tsynapse/api';
import { ArrowUp } from '@tamagui/lucide-icons';
import { View, XStack } from 'tamagui';

import { useDraft } from '@/drafts/use-draft';

import { startHref } from '../agent-routes';
import { AttachButton } from '../attachments/attach-button';
import { AttachedStrip } from '../attachments/attached-strip';
import { isAttachmentGone } from '../attachments/gone';
import { useAttachments } from '../attachments/use-attachments';
import { MultilineField } from '../multiline-field';
import { hasEnded } from '../overview/arrange-sessions';

import { Failure } from './failure';
import { useSendMessage } from './session-queries';
import { SquareButton } from './square-button';
import { StopButton, useStoppedTurn } from './stop-button';
import { useEndingAgent } from './use-ending-agent';

const messageLimit = 100_000;

export const draftOf = (sessionId: string) => `agent/${sessionId}`;

type ComposerProps = { readonly session: AgentSession; readonly computer: string };

export function Composer({ session, computer }: ComposerProps) {
  const { text, setText, forgetIfStill, keyFor } = useDraft(draftOf(session.id));
  const attachments = useAttachments(draftOf(session.id));
  const message = useSendMessage(session.id, (sent) => {
    forgetIfStill(sent.text);
    attachments.forgetSent(sent.attachments);
  });
  const stop = useStopSession(session.id);
  const ended = hasEnded(session);
  const waits = session.continues !== undefined;
  const blank = text.trim() === '' && attachments.isEmpty;
  const isReady = !blank && attachments.isUploaded;

  const send = () => {
    if (!isReady || message.isPending) return;
    const { ids } = attachments;
    message.mutate(
      { text, attachments: ids, key: keyFor(text, ids.join()) },
      { onError: (error) => isAttachmentGone(error) && attachments.uploadAll() },
    );
  };

  return (
    <>
      <Failure what="Message" error={message.error} />
      <Failure what="Stop" error={stop.error} />
      <AttachedStrip
        shown={attachments.shown}
        onRemove={attachments.remove}
        onTryAgain={attachments.tryAgain}
      />
      <XStack gap="$2" items="flex-end">
        {ended ? (
          <SquareButton
            label="Start again with the same settings"
            icon={RotateCcw}
            busy={false}
            onPress={() => router.push(startHref(session.id))}
          />
        ) : (
          <SquareButton
            label={waits ? 'Do not wait' : 'Stop the agent'}
            icon={Square}
            busy={stop.isPending}
            onPress={() => void askAndStop()}
          />
        )}
        <AttachButton count={attachments.shown.length} onPicked={attachments.add} />
        <View flex={1} minW={0}>
          <MultilineField
            label="Message to the agent"
            labelShown={false}
            placeholder={ended ? 'Send a message to go on' : 'Message'}
            value={text}
            onChangeText={setText}
            onSubmit={send}
            maxLength={messageLimit}
            minH={44}
            tallest={160}
            rows={1}
          />
        </View>
        <SquareButton
          label="Send the message"
          icon={ArrowUp}
          primary
          busy={message.isPending}
          disabled={!isReady}
          onPress={send}
        />
      </XStack>
    </>
  );
}
