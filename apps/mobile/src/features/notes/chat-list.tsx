import { t } from '@lingui/core/macro';
import { Group, Row, StatusDot, Text } from '@tsynapse/ui';
import { ScrollView, XStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { timeInDay } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { ChatFace, chatFaceSize } from './chat-face';
import type { ChatPlace } from './chat-places';

const enoughForALine = 200;

type ChatRowProps = {
  readonly place: ChatPlace;
  readonly ownId: string | undefined;
  readonly now: number;
  readonly shown?: boolean;
  readonly onPress: () => void;
};

export function ChatRow({ place, ownId, now, shown = false, onPress }: ChatRowProps) {
  const { name, latest } = place;
  const isNew = place.isNew && !shown;
  const body = latest?.body.slice(0, enoughForALine).replaceAll(/\s+/g, ' ');
  const said = body !== undefined && latest?.deviceId === ownId ? t`You: ${body}` : body;
  return (
    <Row
      title={name}
      titleLines={1}
      detail={latest ? said : undefined}
      detailLines={1}
      label={[name, isNew && t`new message`, latest && said].filter(Boolean).join('. ')}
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
  readonly shownId: string | undefined;
  readonly onChoose: (place: ChatPlace) => void;
};

export function ChatList({ places, ownId, shownId, onChoose }: ChatListProps) {
  const now = useNow();
  return (
    <ScrollView flex={1}>
      <PageColumn kind="list" pt={pageEdge} pb={spaceBelow}>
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
