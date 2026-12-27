import { plural, t } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';
import { useWindowDimensions } from 'react-native';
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
const noChat = { title: 'Choose a chat', message: 'Its messages appear here.' };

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
      <KeyboardFrame>
        <PageColumn kind="list" px={0} flex={1} pb="$3">
          <View flex={1} mb="$3" {...(framed ? frame : {})}>
            <FeedList
              feed={waiting.length > 0 ? { ...notes, items: notes.items ?? [] } : notes}
              newestAt="bottom"
              loading={t`Loading messages…`}
              failed={t`Could not load messages`}
              empty={{
                title: t`No messages yet`,
                message: t`What you write here reaches every device on your tailnet.`,
              }}
              countNew={(count) => plural(count, { one: '# new message', other: '# new messages' })}
              gap={0}
              rowsOf={(items) => [
                ...waitingRows(waiting),
                ...noteRows(
                  items.filter(({ id }) => !removed.has(id)),
                  now,
                  sentAs,
                ),
              ]}
              keyOf={({ key }) => key}
              renderRow={renderRow}
            />
          </View>
          <View px={pageEdge}>
            <NoteComposer
              text={text}
              full={waiting.length >= mostWaiting}
              onChange={setText}
              onSend={send}
            />
          </View>
        </PageColumn>
      </KeyboardFrame>
    </View>
  );
}
