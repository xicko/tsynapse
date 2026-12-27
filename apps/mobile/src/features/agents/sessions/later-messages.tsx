import { t } from '@lingui/core/macro';
import { Reveal } from '@tsynapse/ui';

import { useLaterMessages } from './later-queries';
import { WaitingList, WaitingRow } from './waiting-list';

const waitsForHub = t`Waits for the hub, for at most 24 hours. It goes out while this app is open.`;

export function LaterMessages({ sessionId }: { readonly sessionId: string }) {
  const { messages, waits, takeBack } = useLaterMessages(sessionId);
  return (
    <Reveal open={messages.length > 0} appears follows inGap="$2">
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
    </Reveal>
  );
}
