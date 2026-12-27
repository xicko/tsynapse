import { t } from '@lingui/core/macro';
import { EmptyState, Reveal } from '@tsynapse/ui';
import { router, useLocalSearchParams } from 'expo-router';
import { View } from 'tamagui';

import { columnStyle } from '@/components/page-column';
import { useDraft } from '@/drafts/use-draft';
import { useHub } from '@/hub/hub-session';
import { KeyboardFrame } from '@/keyboard/keyboard-frame';
import { FeedList } from '@/queries/feed-list';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { useToldAsRead } from '@/reading/use-told-as-read';
import { useToday } from '@/time/use-now';

import { ChatLine } from './chat-line';
import { ChatList } from './chat-list';
import { useChatPlaces, type ChatPlace } from './chat-places';
import { ChatView } from './chat-view';

const page = '/message';
const noChat = { title: t`Choose a chat`, message: t`Its messages appear here.` };

const choose = ({ deviceId }: ChatPlace) => router.setParams({ show: deviceId });

export function NotesScreen() {
  const { hubUrl } = useHub();
  const notes = useNotes();
  const removed = useRemovedNotes();
  const { text, setText } = useDraft('note');
  const waiting = useWaitingStore((state) => state.notes).filter((note) => note.hubUrl === hubUrl);
  const sentAs = useWaitingStore((state) => state.sentAs);
  const { current, devices } = useTailnetDevices();
  const today = useToday();
  useToldAsRead('note', notes.items, current?.id);
  const nameOf = (deviceId: string) => devices.find(({ id }) => id === deviceId)?.displayName;

  const isAlone = places.length === 1 && show === undefined;
  const choice = { places, shownId: place?.id, onChoose: choose };
  const chatIn = (chat: ChatPlace | undefined) => {
    if (!chat) return <EmptyState {...noChat} />;
    if (chat.needsNewerHub) return <NeedsUpdate />;
    return <ChatView key={chat.id} place={chat} devices={devices} ownId={ownId} />;
  };

  if (hasDetails && !isAlone) {
    return (
      <NoteRow
        note={note}
        sender={nameOf(note.deviceId)}
        own={note.deviceId === current?.id}
        startsRun={startsRun}
        endsRun={endsRun}
      />
    );
  }
  return (
    <View flex={1} bg="$background">
      <KeyboardFrame>
        <View {...columnStyle('list')} flex={1} pb="$3">
          <View
            flex={1}
            mb="$3"
            rounded="$5"
            borderWidth="$line.hairline"
            borderColor="$borderColor"
            overflow="hidden"
            bg="$surface"
          >
            <FeedList
              feed={waiting.length > 0 ? { ...notes, items: notes.items ?? [] } : notes}
              newestAt="bottom"
              loading="Loading notes…"
              failed="Could not load notes"
              empty={{
                title: 'No notes yet',
                message: 'What you write here reaches every device on your tailnet.',
              }}
              countNew={(count) => `${count} new note${count === 1 ? '' : 's'}`}
              gap={0}
              rowsOf={(items) => [
                ...waitingRows(waiting),
                ...noteRows(
                  items.filter(({ id }) => !removed.has(id)),
                  today,
                  sentAs,
                ),
              ]}
              keyOf={({ key }) => key}
              renderRow={renderRow}
            />
          </View>
          <NoteComposer
            text={text}
            full={waiting.length >= mostWaiting}
            onChange={setText}
            onSend={send}
          />
        </View>
      </KeyboardFrame>
    </View>
  );
}
