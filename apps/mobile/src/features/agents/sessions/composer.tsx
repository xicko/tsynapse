import { t } from '@lingui/core/macro';
import { IconButton, scale, Swap } from '@tsynapse/ui';
import type { AgentSession } from '@tsynapse/api';
import { ArrowUp } from '@tamagui/lucide-icons';
import { View, XStack, YStack } from 'tamagui';

import { Failure } from '@/components/failure';
import { givesWay } from '@/components/giving-way';
import { SendingLine, useIsSlow } from '@/components/sending-line';
import { useStillShown } from '@/components/use-still-shown';
import { useDraft } from '@/drafts/use-draft';
import { wasRefused } from '@/hub/refused';
import { showFailure } from '@/hub/show-failure';
import { useOffline } from '@/hub/use-offline';

import { AttachButton } from '../attachments/attach-button';
import { AttachedStrip } from '../attachments/attached-strip';
import { isAttachmentGone } from '../attachments/gone';
import { useAttachments } from '../attachments/use-attachments';
import { CommentStrip } from '../changes/comment-strip';
import { withComments } from '../changes/comment-text';
import { useComments } from '../changes/use-comments';
import { MultilineField } from '../multiline-field';
import { useOffer } from '../next-message/next-message-area';
import { hasEnded } from '../overview/arrange-sessions';
import { useWhen, WhenChoice } from '../queue/when-choice';
import { useSendLater } from '../queue/use-send-later';
import { SettingsLine } from '../steering/settings-line';
import { FieldBelow } from '../room-for-field';
import { useSuggestionField } from '../suggestions/suggestion-area';
import { MicrophoneButton } from '../voice/microphone-button';
import { offersVoice, useVoice } from '../voice/use-voice';
import { WithVoice } from '../voice/voice-strip';

import { isHubAway, useLaterMessages } from './later-queries';
import { extrasOf } from './message-request';
import { sessionDraft } from './session-draft';
import { useSendMessage, type Outgoing } from './session-queries';
import { StopButton, useStoppedTurn } from './stop-button';
import { useEndingAgent } from './use-ending-agent';

const messageLimit = 100_000;
const mostLines = 6;

type ComposerProps = { readonly session: AgentSession; readonly computer: string };

export function Composer({ session, computer }: ComposerProps) {
  const { text, setText, forgetIfStill, keyFor, renewKey } = useDraft(sessionDraft(session.id));
  const attachments = useAttachments(sessionDraft(session.id));
  const { comments, remove, forgetSent, size } = useComments(session.id);
  const forget = (sent: Outgoing) => {
    forgetIfStill(sent.text);
    attachments.forgetSent(sent.attachments);
    forgetSent(sent.comments);
  };
  const message = useSendMessage(session.id, forget);
  const isSlow = useIsSlow(message.isPending);
  const shown = useStillShown();
  const offline = useOffline();
  const later = useLaterMessages(session.id);
  const ending = useEndingAgent(session, computer);
  const turn = useStoppedTurn(session, ending);
  const { field, takesKey, onLayout } = useSuggestionField();
  const offer = useOffer();
  const ended = hasEnded(session);
  const choice = useWhen(session);
  const sendLater = useSendLater(session);
  const voice = useVoice(sessionDraft(session.id));
  const blank = text.trim() === '' && attachments.isEmpty && comments.length === 0;
  const isReady = !blank && attachments.isUploaded;

  const keepForLater = (outgoing: Outgoing) => {
    later.sendLater({
      text: withComments(outgoing.text, outgoing.comments),
      attached: attachments.shown.map(({ progress: _, ...item }) => item),
      key: outgoing.key,
      when: outgoing.when,
    });
    forget(outgoing);
    message.reset();
  };

  const send = () => {
    if (!isReady || message.isPending) return;
    const { ids } = attachments;
    const outgoing = {
      text,
      attachments: ids,
      comments,
      key: keyFor(text, extrasOf(ids, comments)),
      when: choice.when,
    };
    if (offline || later.messages.length > 0) {
      keepForLater(outgoing);
      return;
    }
    void message.mutateOnce(outgoing)?.catch((error: unknown) => {
      if (isAttachmentGone(error)) attachments.uploadAll();
      if (wasRefused(error)) renewKey();
      if (isHubAway(error)) keepForLater(outgoing);
      else if (!shown.current) showFailure(t`Message not sent`, error);
    });
  };

  return (
    <FieldBelow
      rows={
        <>
          <Failure what={t`Message`} error={message.error} />
          <Failure what={t`Stop`} error={turn.error} />
          <Failure what={t`End the agent`} error={ending.error} />
          <AttachedStrip
            shown={attachments.shown}
            onRemove={attachments.remove}
            onTryAgain={attachments.tryAgain}
          />
          <CommentStrip comments={comments} onRemove={remove} />
          <WhenChoice hasMessage={!blank} computer={computer} choice={choice} onLater={sendLater} />
        </>
      }
    >
      <YStack gap="$2" onLayout={onLayout}>
        <WithVoice voice={voice} mostLines={mostLines}>
          <View
            ref={(around) => offer.aroundField(around)}
            shrink={givesWay.early}
            minH="$true"
            justify="flex-end"
          >
            <MultilineField
              isDraft
              label={t`Message to the agent`}
              labelShown={false}
              placeholder={ended ? t`Message to continue` : t`Message`}
              value={text}
              onChangeText={setText}
              onSubmit={send}
              takesKey={(key) => takesKey(key) || offer.takesKey(key)}
              maxLength={messageLimit - size}
              minH={scale.size.true}
              mostLines={mostLines}
              pl={scale.size.true}
              {...(offersVoice ? { pr: scale.size.true } : {})}
              {...field}
            />
            <View position="absolute" l={0} b={0}>
              <AttachButton
                look="ghost"
                count={attachments.shown.length}
                onPicked={attachments.add}
              />
            </View>
            {offersVoice ? <MicrophoneButton voice={voice} /> : null}
          </View>
        </WithVoice>
        <XStack items="center" gap="$2">
          <View flex={1} minW={0}>
            <Swap at={isSlow ? 'sending' : 'settings'}>
              {isSlow ? <SendingLine /> : <SettingsLine session={session} />}
            </Swap>
          </View>
          <StopButton session={session} turn={turn} ending={ending} />
          <IconButton
            label={t`Send the message`}
            icon={ArrowUp}
            look="primary"
            busy={message.isPending}
            disabled={!isReady}
            onPress={send}
          />
        </XStack>
      </YStack>
    </FieldBelow>
  );
}
