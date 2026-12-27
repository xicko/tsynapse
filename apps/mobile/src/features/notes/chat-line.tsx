import { Info } from '@tamagui/lucide-icons';
import { faded, focusRing, IconButton, scale, StatusDot, Text } from '@tsynapse/ui';
import { Platform, ScrollView } from 'react-native';
import { View, XStack } from 'tamagui';

import { pageEdge } from '@/components/page-column';
import { explains } from '@/explained/explained-sheet';

import { ChatFace, chatFaceSize } from './chat-face';
import { useIsNew, type ChatPlace } from './chat-places';

const reachable = Platform.OS === 'web' ? {} : { accessible: true };
const itemWidth = scale.space[9];

type ChatItemProps = {
  readonly place: ChatPlace;
  readonly ownId: string | undefined;
  readonly shown: boolean;
  readonly onPress: () => void;
};

function ChatItem({ place, ownId, shown, onPress }: ChatItemProps) {
  const isNew = useIsNew(place, ownId) && !shown;
  return (
    <View
      {...reachable}
      tag="button"
      role="tab"
      aria-selected={shown}
      aria-label={isNew ? `${place.name}, new message` : place.name}
      items="center"
      p={0}
      borderWidth={0}
      bg="transparent"
      gap="$1"
      width={itemWidth}
      py="$1.5"
      rounded="$4"
      cursor="pointer"
      hoverStyle={{ opacity: faded.hovered }}
      pressStyle={{ opacity: faded.pressed }}
      focusVisibleStyle={focusRing}
      onPress={onPress}
    >
      <View
        p="$1.5"
        rounded="$round"
        borderWidth="$line.strong"
        borderColor={shown ? '$accentText' : 'transparent'}
        bg={shown ? '$accentSurface' : '$control'}
      >
        <ChatFace place={place} size={chatFaceSize} />
        {isNew ? (
          <View position="absolute" t={0} r={0}>
            <StatusDot tone="info" />
          </View>
        ) : null}
      </View>
      <Text
        maxW="100%"
        px="$1"
        fontSize="$1"
        fontWeight={shown ? '600' : '400'}
        color={shown ? '$accentText' : '$textMuted'}
        numberOfLines={1}
      >
        {place.name}
      </Text>
    </View>
  );
}

type ChatLineProps = {
  readonly places: readonly ChatPlace[];
  readonly ownId: string | undefined;
  readonly shownId: string;
  readonly onChoose: (place: ChatPlace) => void;
};

export function ChatLine({ places, ownId, shownId, onChoose }: ChatLineProps) {
  return (
    <ScrollView
      horizontal
      showsHorizontalScrollIndicator={false}
      keyboardShouldPersistTaps="handled"
      style={{ flexGrow: 0 }}
      contentContainerStyle={{ paddingHorizontal: pageEdge / 2, alignItems: 'center' }}
    >
      <XStack role="tablist" aria-label="Chats">
        {places.map((place) => (
          <ChatItem
            key={place.id}
            place={place}
            ownId={ownId}
            shown={place.id === shownId}
            onPress={() => onChoose(place)}
          />
        ))}
      </XStack>
      <IconButton
        label="About chats"
        icon={Info}
        iconColor="$textMuted"
        aria-haspopup="dialog"
        onPress={() => explains('chats')('Chats')}
      />
    </ScrollView>
  );
}
