import { t } from '@lingui/core/macro';
import { scale, showToast } from '@tsynapse/ui';
import type { AgentSession } from '@tsynapse/api';
import { View } from 'tamagui';

import { Failure } from '@/components/failure';
import { givesWay } from '@/components/giving-way';
import { useIsSlow } from '@/components/sending-line';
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
import { useCanWait, waysToSend, type When } from '../queue/when-choice';
import { useSendLater } from '../queue/use-send-later';
import { FieldBelow } from '../room-for-field';
import { useSuggestionField } from '../suggestions/suggestion-area';
import { MicrophoneButton } from '../voice/microphone-button';
import { offersVoice, useVoice } from '../voice/use-voice';
import { WithVoice } from '../voice/voice-strip';

import { useHasKeys } from './has-keys';
import { isHubAway, useLaterMessages } from './later-queries';
import { MessageBox } from './message-box';
import { MessageControls } from './message-controls';
import { extrasOf } from './message-request';
import { useQuietSize } from './quiet-size';
import { newLineItem } from './new-line-item';
import { SendOrStop } from './send-or-stop';
import { sessionDraft } from './session-draft';
import { useSendMessage, type Outgoing } from './session-queries';
import { inMenu, stopsWith, turnActionOf, useStoppedTurn } from './turn-action';
import { useEndingAgent } from './use-ending-agent';

const messageLimit = 100_000;
const mostLines = 8;
const leastHeight = offersVoice ? scale.size[7] : scale.size[6];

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
  const { field, isFocused, takesKey, onLayout } = useSuggestionField();
  const offer = useOffer();
  const ended = hasEnded(session);
  const canWait = useCanWait(session, computer);
  const quiet = useQuietSize();
  const hasKeys = useHasKeys();
  const sendLater = useSendLater(session);
  const voice = useVoice(sessionDraft(session.id));
  const blank = text.trim() === '' && attachments.isEmpty && comments.length === 0;
  const isReady = !blank && attachments.isUploaded;
  const action = turnActionOf({ session, turn, ending });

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

  const send = (when: When = 'now') => {
    if (!isReady || message.isPending) return;
    const { ids } = attachments;
    const outgoing = {
      text,
      attachments: ids,
      comments,
      key: keyFor(text, extrasOf(ids, comments)),
      when,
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

  const sendAfterTurn = () => {
    if (canWait.blocked) showToast({ title: canWait.blocked, tone: 'error' });
    else send(canWait.inTurn ? 'after_turn' : 'now');
  };

  const sendsWith = (key: string): boolean => {
    if (!hasKeys || !['Enter', 'Alt+Enter'].includes(key)) return false;
    if (key === 'Enter') send();
    else sendAfterTurn();
    return true;
  };

  const notYet = isReady ? undefined : t`It can be sent when everything above is uploaded.`;
  const ways = [
    ...waysToSend({ canWait, blocked: notYet, hasKeys, onSend: send, onLater: sendLater }),
    ...(hasKeys ? [newLineItem(offer.focusField)] : []),
    ...inMenu(action, hasKeys),
  ];

  return (
    <MessageBox isFocused={isFocused} onLayout={onLayout}>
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
          </>
        }
      >
        <WithVoice voice={voice} mostLines={mostLines} inBox>
          <View
            ref={(around) => offer.aroundField(around)}
            shrink={givesWay.early}
            minH={leastHeight}
            mt="$2"
            justify="flex-end"
          >
            <MultilineField
              isDraft
              isBare
              label={t`Message to the agent`}
              labelShown={false}
              placeholder={ended ? t`Message to continue` : t`Write to the agent`}
              value={text}
              onChangeText={setText}
              onSubmit={() => send()}
              takesKey={(key) =>
                takesKey(key) || offer.takesKey(key) || stopsWith(key, action) || sendsWith(key)
              }
              maxLength={messageLimit - size}
              minH={leastHeight}
              mostLines={mostLines}
              fontSize={quiet.isDesk ? '$3' : '$4'}
              px="$4"
              pt="$1"
              pb="$1"
              {...(offersVoice ? { pr: scale.size.true } : {})}
              {...field}
            />
            {offersVoice ? <MicrophoneButton voice={voice} /> : null}
          </View>
        </WithVoice>
        <MessageControls
          session={session}
          isSlow={isSlow}
          attach={
            <AttachButton
              look="ghost"
              quiet={quiet}
              count={attachments.shown.length}
              onPicked={attachments.add}
            />
          }
        >
          <SendOrStop
            isBlank={blank}
            action={action}
            send={{ isReady, isPending: message.isPending, ways, onPress: () => send() }}
          />
        </MessageControls>
      </FieldBelow>
    </MessageBox>
  );
}
