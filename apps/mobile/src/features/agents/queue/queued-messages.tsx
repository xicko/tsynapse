import type { AgentSession, WaitingMessage } from '@tsynapse/api';
import { ArrowUp, Pencil, X } from '@tamagui/lucide-icons';
import { Button, FadeIn, Reveal, showToast, Swap } from '@tsynapse/ui';
import { ScrollView } from 'react-native';
import { Text, XStack, YStack } from 'tamagui';

import { showFailure } from '@/hub/show-failure';

import { attachedFrom, describeAttachments } from '../attachments/attachment';
import { revealHidden } from '../text/plain-text';
import { PlainText } from '../text/plain-text-view';
import { Failure } from '../sessions/failure';
import { useTakeBack, useWaitingMessages } from '../sessions/waiting-queries';

import { describeHeld } from './held';
import { useSendNow } from './queue-queries';
import { openQueuedMessage } from './queued-message-sheet';
import { useComposerDraft } from './use-composer-draft';

const tallest = 180;

const attachedTo = ({ attachments = [] }: WaitingMessage) => describeAttachments(attachments);
const nameOf = (message: WaitingMessage) =>
  revealHidden(message.text.slice(0, 80)) || attachedTo(message);

type QueuedRowProps = {
  readonly message: WaitingMessage;
  readonly isSending: boolean;
  readonly isRemoving: boolean;
  readonly onEdit: () => void;
  readonly onSend: () => void;
  readonly onRemove: () => void;
};

function QueuedRow({ message, isSending, isRemoving, onEdit, onSend, onRemove }: QueuedRowProps) {
  const { text } = message;
  const attached = attachedTo(message);
  const name = nameOf(message);
  const isBusy = isSending || isRemoving;
  return (
    <XStack items="center" gap="$1">
      <Button
        look="ghost"
        aria-label={`Edit: ${name}`}
        flex={1}
        minW={0}
        height="auto"
        minH={44}
        px="$2"
        py="$1"
        justify="flex-start"
        disabled={isBusy}
        onPress={onEdit}
      >
        <XStack flex={1} minW={0} items="center" gap="$2">
          <Pencil size={14} color="$textMuted" />
          <YStack flex={1} minW={0}>
            {text ? (
              <PlainText fontSize="$2" color="$color" numberOfLines={2}>
                {text}
              </PlainText>
            ) : null}
            {attached ? (
              <Text fontSize="$2" color="$textMuted">
                {text ? `With ${attached}` : attached}
              </Text>
            ) : null}
          </YStack>
        </XStack>
      </Button>
      <Button
        look="ghost"
        aria-label={`Send now: ${name}`}
        width={44}
        height={44}
        p={0}
        icon={<ArrowUp size={18} />}
        busy={isSending}
        disabled={isBusy}
        onPress={onSend}
      />
      <Button
        look="ghost"
        aria-label={`Remove: ${name}`}
        width={44}
        height={44}
        p={0}
        icon={<X size={18} />}
        busy={isRemoving}
        disabled={isBusy}
        onPress={onRemove}
      />
    </XStack>
  );
}

type QueuedMessagesProps = {
  readonly session: AgentSession;
  readonly computer: string;
  readonly away: boolean;
};

export function QueuedMessages({ session, computer, away }: QueuedMessagesProps) {
  const { data } = useWaitingMessages(session.id);
  const queued = data?.items.filter(({ afterTurn }) => afterTurn) ?? [];
  const sendNow = useSendNow(session.id);
  const takeBack = useTakeBack(session.id);
  const toComposer = useComposerDraft(session.id);

  const remove = ({ id, text, attachments = [] }: WaitingMessage) => {
    takeBack.mutate(id, {
      onSuccess: () =>
        showToast({
          title: 'Removed from the queue',
          action: {
            label: 'Keep as draft',
            onPress: () => toComposer(text, attachedFrom(attachments)),
          },
        }),
      onError: (error) => showFailure('Could not remove the message', error),
    });
  };

  const next =
    queued.length === 1 ? 'Goes out after this turn' : 'Go out one by one, each after a turn';
  const expected = away && session.state === 'idle' ? `Waits until ${computer} is back` : next;
  const note = data?.held ? describeHeld(data.held, computer) : expected;

  return (
    <>
      <Reveal open={queued.length > 0} appears follows inGap="$2">
        <YStack gap="$1" p="$1" pt="$2" rounded="$4" borderWidth={1} borderColor="$borderColor">
          <Swap at={note}>
            <Text
              role="status"
              px="$2"
              fontSize="$2"
              fontWeight="600"
              color={data?.held ? '$warningText' : '$textMuted'}
            >
              {note}
            </Text>
          </Swap>
          <ScrollView style={{ maxHeight: tallest }} keyboardShouldPersistTaps="handled">
            <YStack gap="$1">
              {queued.map((message) => (
                <FadeIn key={message.id}>
                  <QueuedRow
                    message={message}
                    isSending={sendNow.isPending && sendNow.variables === message.id}
                    isRemoving={takeBack.isPending && takeBack.variables === message.id}
                    onEdit={() => openQueuedMessage(session, message)}
                    onSend={() => sendNow.mutate(message.id)}
                    onRemove={() => remove(message)}
                  />
                </FadeIn>
              ))}
            </YStack>
          </ScrollView>
        </YStack>
      </Reveal>
      <Failure what="Sending now" error={sendNow.error} />
    </>
  );
}
