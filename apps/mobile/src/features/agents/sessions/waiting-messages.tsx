import type { AgentSession } from '@tsynapse/api';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { Failure } from '@/components/failure';

import { WaitingList, WaitingRow } from './waiting-list';
import { useTakeBack, useWaitingMessages } from './waiting-queries';

type WaitingMessagesProps = { readonly session: AgentSession; readonly computer: string };

export function WaitingMessages({ session, computer }: WaitingMessagesProps) {
  const { data } = useWaitingMessages(session.id);
  const messages = data?.items.filter(({ afterTurn }) => !afterTurn) ?? [];
  const takeBack = useTakeBack(session.id);
  const [chosen, setChosen] = useState<string>();
  if (messages.length === 0) return <Failure what="Taking back" error={takeBack.error} />;
  return (
    <WaitingList title={`Waits until ${computer} is back, for at most 24 hours`}>
      <YStack gap="$2">
        {messages.map(({ id, text, attachments = [] }) => (
          <WaitingRow
            key={id}
            text={text}
            attachments={attachments}
            busy={takeBack.isPending && chosen === id}
            onTakeBack={() => {
              setChosen(id);
              takeBack.mutate(id);
            }}
          />
        ))}
      </YStack>
      <Failure what="Taking back" error={takeBack.error} />
    </WaitingList>
  );
}
