import type { AgentSession } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { Failure } from '@/components/failure';
import { useStillShown } from '@/components/use-still-shown';
import { showFailure } from '@/hub/show-failure';

import { attachedFrom } from '../attachments/attachment';
import { useComposerDraft } from '../queue/use-composer-draft';

import { WaitingList, WaitingRow } from './waiting-list';
import { useTakeBack, useWaitingMessages } from './waiting-queries';

type WaitingMessagesProps = { readonly session: AgentSession; readonly computer: string };

export function WaitingMessages({ session, computer }: WaitingMessagesProps) {
  const { data } = useWaitingMessages(session.id);
  const messages = data?.items.filter(({ afterTurn }) => !afterTurn) ?? [];
  const takeBack = useTakeBack(session.id);
  const toComposer = useComposerDraft(session.id);
  const [chosen, setChosen] = useState<string>();
  const shown = useStillShown();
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
              void takeBack.mutateOnce(id)?.then(
                () =>
                  showToast({
                    title: 'Message taken back',
                    action: {
                      label: 'Keep as draft',
                      onPress: () => toComposer(text, attachedFrom(attachments)),
                    },
                  }),
                (error: unknown) => {
                  if (!shown.current) showFailure('The message was not taken back', error);
                },
              );
            }}
          />
        ))}
      </YStack>
      <Failure what="Taking back" error={takeBack.error} />
    </WaitingList>
  );
}
