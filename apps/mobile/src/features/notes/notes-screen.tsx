import { t } from '@lingui/core/macro';
import { router, useLocalSearchParams } from 'expo-router';
import { View } from 'tamagui';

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
  const { places, placeOf, devices, ownId } = useChatPlaces();
  const place = placeOf(show);
  useTellPart(place.deviceId === undefined ? page : `${page}/${place.deviceId}`, page);
  useTitleInPage(place.deviceId === undefined ? undefined : place.name);

  const isAlone = places.length === 1 && place.deviceId === undefined;
  const choice = { places, shownId: place.id, onChoose: choose };
  const chatIn = (id: string) => (
    <ChatView key={id} place={placeOf(id)} devices={devices} ownId={ownId} />
  );

  if (hasDetails && !isAlone) {
    return (
      <ListAndDetails shown={place.id} nothing={noChat} details={chatIn}>
        <ChatList {...choice} ownId={ownId} />
      </ListAndDetails>
    );
  }
  return (
    <View flex={1} bg="$background">
      {isAlone ? null : <ChatLine {...choice} />}
      {chatIn(place.id)}
    </View>
  );
}
