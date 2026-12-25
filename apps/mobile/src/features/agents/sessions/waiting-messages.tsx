import type { AgentSession, WaitingMessage } from '@tsynapse/api';
import { Button } from '@tsynapse/ui';
import { useState } from 'react';
import { ScrollView } from 'react-native';
import { Text, XStack, YStack } from 'tamagui';

import { describeAttachments } from '../attachments/attachment';
import { revealHidden } from '../text/plain-text';
import { PlainText } from '../text/plain-text-view';

import { Failure } from './failure';
import { useTakeBack, useWaitingMessages } from './waiting-queries';

const tallest = 160;

type WaitingRowProps = {
  readonly message: WaitingMessage;
  readonly busy: boolean;
  readonly onTakeBack: () => void;
};

function WaitingRow({ message, busy, onTakeBack }: WaitingRowProps) {
  const { text, attachments = [] } = message;
  const attached = describeAttachments(attachments);
  return (
    <XStack items="center" gap="$2">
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
      <Button
        aria-label={`Take back: ${revealHidden(text.slice(0, 80)) || attached}`}
        busy={busy}
        disabled={busy}
        onPress={onTakeBack}
      >
        Take back
      </Button>
    </XStack>
  );
}

type WaitingMessagesProps = { readonly session: AgentSession; readonly computer: string };

export function WaitingMessages({ session, computer }: WaitingMessagesProps) {
  const { data } = useWaitingMessages(session.id);
  const messages = data?.items.filter(({ afterTurn }) => !afterTurn) ?? [];
  const takeBack = useTakeBack(session.id);
  const [chosen, setChosen] = useState<string>();
  if (messages.length === 0) return <Failure what="Taking back" error={takeBack.error} />;
  return (
    <YStack gap="$2" p="$3" rounded="$4" borderWidth={1} borderColor="$borderColor">
      <Text role="status" fontSize="$2" fontWeight="600" color="$textMuted">
        {`Waits until ${computer} is back, for at most 24 hours`}
      </Text>
      <ScrollView style={{ maxHeight: tallest }} keyboardShouldPersistTaps="handled">
        <YStack gap="$2">
          {messages.map((message) => (
            <WaitingRow
              key={message.id}
              message={message}
              busy={takeBack.isPending && chosen === message.id}
              onTakeBack={() => {
                setChosen(message.id);
                takeBack.mutate(message.id);
              }}
            />
          ))}
        </YStack>
      </ScrollView>
      <Failure what="Taking back" error={takeBack.error} />
    </YStack>
  );
}
