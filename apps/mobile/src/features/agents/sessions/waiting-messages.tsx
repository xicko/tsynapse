import { plural, t } from '@lingui/core/macro';
import type { AgentSession } from '@tsynapse/api';
import { Hourglass } from '@tamagui/lucide-icons';
import { showToast } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { showFailure } from '@/hub/show-failure';

import { attachedFrom } from '../attachments/attachment';
import type { Glance } from '../glances/glance';
import { useComposerDraft } from '../queue/use-composer-draft';

import { WaitingList, WaitingRow } from './waiting-list';
import { useTakeBack, useWaitingMessages } from './waiting-queries';

type WaitingMessagesProps = { readonly session: AgentSession; readonly computer: string };

function useWaiting(session: AgentSession) {
  const { data } = useWaitingMessages(session.id);
  return data?.items.filter(({ afterTurn }) => !afterTurn) ?? [];
}

function WaitingMessages({ session, computer }: WaitingMessagesProps) {
  const messages = useWaiting(session);
  const takeBack = useTakeBack(session.id);
  const toComposer = useComposerDraft(session.id);
  const [chosen, setChosen] = useState<string>();
  if (messages.length === 0) return null;
  return (
    <WaitingList title={t`Waits until ${computer} is back, for at most 24 hours`}>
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
                    title: t`Message taken back`,
                    action: {
                      label: t`Keep as draft`,
                      onPress: () => toComposer(text, attachedFrom(attachments)),
                    },
                  }),
                (error: unknown) => showFailure(t`The message was not taken back`, error),
              );
            }}
          />
        ))}
      </YStack>
    </WaitingList>
  );
}

export function useWaitingGlance(waiting: WaitingMessagesProps): Glance | undefined {
  const { length } = useWaiting(waiting.session);
  const { computer } = waiting;
  if (length === 0) return undefined;
  return {
    name: 'waiting',
    icon: Hourglass,
    count: length,
    words: plural(length, { one: `# waits for ${computer}`, other: `# wait for ${computer}` }),
    opened: <WaitingMessages {...waiting} />,
  };
}
