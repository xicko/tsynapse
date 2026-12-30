import { plural, t } from '@lingui/core/macro';
import { CloudOff } from '@tamagui/lucide-icons';

import type { Glance } from '../glances/glance';

import { useLaterMessages } from './later-queries';
import { WaitingList, WaitingRow } from './waiting-list';

const waitsForHub = t`Waits for the hub, for at most 24 hours. It is sent while this app is open.`;

function LaterMessages({ sessionId }: { readonly sessionId: string }) {
  const { messages, waits, takeBack } = useLaterMessages(sessionId);
  if (messages.length === 0) return null;
  return (
    <WaitingList title={waits ? waitsForHub : t`Sending…`}>
      {messages.map((message) => (
        <WaitingRow
          key={message.key}
          text={message.text}
          attachments={message.attached}
          onTakeBack={() => takeBack(message)}
        />
      ))}
    </WaitingList>
  );
}

export function useLaterGlance(sessionId: string): Glance | undefined {
  const { messages, waits } = useLaterMessages(sessionId);
  if (messages.length === 0) return undefined;
  return {
    name: 'later',
    icon: CloudOff,
    count: messages.length,
    words: waits
      ? plural(messages.length, { one: '# waits for the hub', other: '# wait for the hub' })
      : t`Sending…`,
    opened: <LaterMessages sessionId={sessionId} />,
  };
}
