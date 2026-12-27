import { Group, Row, StatusDot, Text, WithInfo } from '@tsynapse/ui';
import { ScrollView, XStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { explains } from '@/explained/explained-sheet';
import { timeInDay } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { ChatFace, chatFaceSize } from './chat-face';
import { useIsNew, type ChatPlace } from './chat-places';

const enoughForALine = 200;

type ChatRowProps = {
  readonly place: ChatPlace;
  readonly ownId: string | undefined;
  readonly now: number;
  readonly shown: boolean;
  readonly onPress: () => void;
};

function ChatRow({ place, ownId, now, shown, onPress }: ChatRowProps) {
  const { name, latest } = place;
  const isNew = useIsNew(place, ownId) && !shown;
  const body = latest?.body.slice(0, enoughForALine).replaceAll(/\s+/g, ' ');
  const said = latest?.deviceId === ownId ? `You: ${body}` : body;
  return (
    <Row
      title={name}
      titleLines={1}
      detail={latest ? said : undefined}
      detailLines={1}
      label={[name, isNew && 'new message', latest && said].filter(Boolean).join('. ')}
      shown={shown}
      leading={<ChatFace place={place} size={chatFaceSize} />}
      trailing={
        <XStack items="center" gap="$2">
          {isNew ? <StatusDot tone="info" /> : null}
          {latest ? (
            <Text fontSize="$1" color="$textMuted">
              {timeInDay(latest.createdAt, now)}
            </Text>
          ) : null}
        </XStack>
      }
      onPress={onPress}
    />
  );
}

type ChatListProps = {
  readonly places: readonly ChatPlace[];
  readonly ownId: string | undefined;
  readonly shownId: string;
  readonly onChoose: (place: ChatPlace) => void;
};

export function ChatList({ places, ownId, shownId, onChoose }: ChatListProps) {
  const now = useNow();
  return (
    <ScrollView flex={1}>
      <PageColumn kind="list" pt={pageEdge} pb={spaceBelow} gap="$2">
        <WithInfo label="chats" onInfo={() => explains('chats')('Chats')}>
          <Text role="heading" fontSize="$2" fontWeight="600" color="$textMuted">
            Chats
          </Text>
        </WithInfo>
        <Group>
          {places.map((place) => (
            <ChatRow
              key={place.id}
              place={place}
              ownId={ownId}
              now={now}
              shown={place.id === shownId}
              onPress={() => onChoose(place)}
            />
          ))}
        </Group>
      </PageColumn>
    </ScrollView>
  );
}
