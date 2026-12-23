import type { AgentSession, WaitingMessage } from '@tsynapse/api';
import { Button } from '@tsynapse/ui';
import { useState } from 'react';
import { ScrollView } from 'react-native';
import { Text, XStack, YStack } from 'tamagui';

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
  return (
    <XStack items="center" gap="$2">
      <PlainText flex={1} fontSize="$2" color="$color" numberOfLines={2}>
        {message.text}
      </PlainText>
      <Button
        aria-label={`Take back: ${revealHidden(message.text.slice(0, 80))}`}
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
  const messages = useWaitingMessages(session.id).data ?? [];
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
