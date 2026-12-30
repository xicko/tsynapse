import { plural, t } from '@lingui/core/macro';
import type { AgentSession, WaitingMessage } from '@tsynapse/api';
import { ArrowUp, ListEnd, Pencil, X } from '@tamagui/lucide-icons';
import { Button, FadeIn, IconButton, Reveal, showToast, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { Failure } from '@/components/failure';
import { revealHidden } from '@/components/plain-text';
import { PlainText } from '@/components/plain-text-view';
import { showFailure } from '@/hub/show-failure';

import { attachedFrom, describeAttachments } from '../attachments/attachment';
import { FoldedList } from '../folded-list';
import type { Glance } from '../glances/glance';
import { useTakeBack, useWaitingMessages } from '../sessions/waiting-queries';

import { describeHeld } from './held';
import { useSendNow } from './queue-queries';
import { openQueuedMessage } from './queued-message-sheet';
import { useComposerDraft } from './use-composer-draft';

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
        aria-label={t`Edit: ${name}`}
        flex={1}
        minW={0}
        height="auto"
        minH="$true"
        px="$2"
        py="$1"
        justify="flex-start"
        disabled={isBusy}
        onPress={onEdit}
      >
        <XStack flex={1} minW={0} items="center" gap="$2">
          <Pencil size="$icon.small" color="$textMuted" />
          <YStack grow={1} shrink={1} flexBasis={0} minW={0}>
            {text ? (
              <PlainText text="left" fontSize="$2" color="$color" numberOfLines={2}>
                {text}
              </PlainText>
            ) : null}
            {attached ? (
              <Text text="left" fontSize="$2" color="$textMuted">
                {text ? t`With ${attached}` : attached}
              </Text>
            ) : null}
          </YStack>
        </XStack>
      </Button>
      <IconButton
        label={t`Send now: ${name}`}
        icon={ArrowUp}
        iconSize="$icon.standard"
        busy={isSending}
        disabled={isBusy}
        onPress={onSend}
      />
      <IconButton
        label={t`Remove: ${name}`}
        icon={X}
        iconSize="$icon.standard"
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

function useQueue(session: AgentSession) {
  const { data } = useWaitingMessages(session.id);
  return { held: data?.held, queued: data?.items.filter(({ afterTurn }) => afterTurn) ?? [] };
}

export function QueuedMessages({
  session,
  computer,
  away,
  mayFold = true,
}: QueuedMessagesProps & { readonly mayFold?: boolean }) {
  const { held, queued } = useQueue(session);
  const sendNow = useSendNow(session.id);
  const takeBack = useTakeBack(session.id);
  const toComposer = useComposerDraft(session.id);

  const remove = ({ id, text, attachments = [] }: WaitingMessage) => {
    void takeBack.mutateOnce(id)?.then(
      () =>
        showToast({
          title: t`Removed from the queue`,
          action: {
            label: t`Keep as draft`,
            onPress: () => toComposer(text, attachedFrom(attachments)),
          },
        }),
      (error: unknown) => showFailure(t`Could not remove the message`, error),
    );
  };

  const next = plural(queued.length, {
    one: 'Is sent after this turn',
    other: '# messages, one after each turn',
  });
  const expected = away && session.state === 'idle' ? t`Waits until ${computer} is back` : next;
  const note = held ? describeHeld(held, computer) : expected;

  return (
    <>
      <Reveal open={queued.length > 0} appears follows inGap="$2">
        <FoldedList
          title={note}
          count={queued.length}
          urgent={held !== undefined}
          mayFold={mayFold}
        >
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
        </FoldedList>
      </Reveal>
      <Failure what={t`Sending now`} error={sendNow.error} />
    </>
  );
}

export function HeldMessages(queue: QueuedMessagesProps) {
  return useQueue(queue.session).held ? <QueuedMessages {...queue} /> : null;
}

export function useQueuedGlance(queue: QueuedMessagesProps): Glance | undefined {
  const { held, queued } = useQueue(queue.session);
  if (held || queued.length === 0) return undefined;
  return {
    name: 'queued',
    icon: ListEnd,
    count: queued.length,
    words: plural(queued.length, { one: '# queued', other: '# queued' }),
    opened: <QueuedMessages {...queue} mayFold={false} />,
  };
}
