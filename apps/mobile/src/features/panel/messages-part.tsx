import { t } from '@lingui/core/macro';
import { Group, Section } from '@tsynapse/ui';

import { ChatRow } from '@/features/notes/chat-list';
import type { useChatPlaces } from '@/features/notes/chat-places';
import { openChat } from '@/features/notes/open-chat';

type MessagesPartProps = {
  readonly chats: ReturnType<typeof useChatPlaces>;
  readonly now: number;
};

export function MessagesPart({ chats, now }: MessagesPartProps) {
  const news = chats.places.filter(({ isNew }) => isNew);
  if (news.length === 0) return null;
  return (
    <Section label={t`New messages`}>
      <Group>
        {news.map((place) => (
          <ChatRow
            key={place.id}
            place={place}
            ownId={chats.ownId}
            now={now}
            onPress={() => openChat(place.deviceId)}
          />
        ))}
      </Group>
    </Section>
  );
}
