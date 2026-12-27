import { t } from '@lingui/core/macro';
import { EmptyState, Reveal } from '@tsynapse/ui';
import { router, useLocalSearchParams } from 'expo-router';
import { View } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
import { useTellPart } from '@/features/agents/overview/part-on-screen';
import { ListAndDetails } from '@/navigation/details/list-and-details';
import { useHasDetails } from '@/navigation/layout-store';
import { useTitleInPage } from '@/navigation/use-window-title';

import { ChatLine } from './chat-line';
import { ChatList } from './chat-list';
import { useChatPlaces, type ChatPlace } from './chat-places';
import { ChatView } from './chat-view';

const page = '/message';
const noChat = { title: t`Choose a chat`, message: t`Its messages appear here.` };

const choose = ({ deviceId }: ChatPlace) => router.setParams({ show: deviceId });

export function NotesScreen() {
  const { show } = useLocalSearchParams<{ show?: string }>();
  const hasDetails = useHasDetails();
  const { places, placeOf, devices, ownId, awaitsItself, isFirstLoad } = useChatPlaces();
  const place = placeOf(show);
  useTellPart(place?.deviceId === undefined ? page : `${page}/${place.deviceId}`, page);
  useTitleInPage(place?.deviceId === undefined ? undefined : place.name);

  const isAlone = places.length === 1 && show === undefined;
  const choice = { places, shownId: place?.id, onChoose: choose };
  const chatIn = (chat: ChatPlace | undefined) => {
    if (!chat) return <EmptyState {...noChat} />;
    if (chat.needsNewerHub) return <NeedsUpdate />;
    return <ChatView key={chat.id} place={chat} {...{ devices, ownId, awaitsItself }} />;
  };

  if (hasDetails && !isAlone) {
    return (
      <ListAndDetails shown={place?.id} nothing={noChat} details={(id) => chatIn(placeOf(id))}>
        <ChatList {...choice} ownId={ownId} />
      </ListAndDetails>
    );
  }
  return (
    <View flex={1} bg="$background">
      <Reveal open={!isAlone || isFirstLoad}>
        <ChatLine {...choice} />
      </Reveal>
      {chatIn(place)}
    </View>
  );
}
