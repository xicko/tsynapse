import { Text } from '@tsynapse/ui';
import { useWindowDimensions } from 'react-native';
import { View } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';
import { useDraft } from '@/drafts/use-draft';
import { useHub } from '@/hub/hub-session';
import { KeyboardFrame } from '@/keyboard/keyboard-frame';
import { useContentSize, useHasSidebar } from '@/navigation/layout-store';
import { FeedList } from '@/queries/feed-list';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { useToldAsRead } from '@/reading/use-told-as-read';
import { useNow } from '@/time/use-now';

import { NoteComposer } from './note-composer';
import { NoteRow } from './note-row';
import { noteRows, waitingRows, type NoteListRow } from './note-rows';
import { useNotes, useRemovedNotes } from './notes-queries';
import { roomBeside } from './room-beside';
import { WaitingRow } from './waiting/waiting-row';
import { mostWaiting, useWaitingStore } from './waiting/waiting-store';

const frame = {
  mx: pageEdge,
  rounded: '$5',
  borderWidth: '$line.hairline',
  borderColor: '$borderColor',
  overflow: 'hidden',
  bg: '$surface',
} as const;

function DayName({ children }: { readonly children: string }) {
  return (
    <Text
      role="heading"
      pt="$4"
      pb="$1"
      text="center"
      fontSize="$2"
      fontWeight="600"
      color="$textMuted"
    >
      {children}
    </Text>
  );
}

export function NotesScreen() {
  const { hubUrl } = useHub();
  const notes = useNotes();
  const removed = useRemovedNotes();
  const { text, setText } = useDraft('note');
  const waiting = useWaitingStore((state) => state.notes).filter((note) => note.hubUrl === hubUrl);
  const sentAs = useWaitingStore((state) => state.sentAs);
  const { current, devices } = useTailnetDevices();
  const now = useNow();
  useToldAsRead('note', notes.items, current?.id);
  const framed = useHasSidebar();
  const room = roomBeside(useContentSize().width, useWindowDimensions().fontScale, framed);

  const send = (body: string) => {
    useWaitingStore.getState().add(hubUrl, body);
    setText('');
    notes.showNewest();
  };
  const editAgain = (body: string) => setText(text ? `${body}\n${text}` : body);

  const renderRow = (row: NoteListRow) => {
    if ('day' in row) return <DayName>{row.day}</DayName>;
    if ('waiting' in row) {
      return <WaitingRow note={row.waiting} room={room} endsRun={row.endsRun} onEdit={editAgain} />;
    }
    const { note, startsRun, endsRun } = row;
    return (
      <NoteRow
        note={note}
        device={devices.find(({ id }) => id === note.deviceId)}
        room={room}
        own={note.deviceId === current?.id}
        startsRun={startsRun}
        endsRun={endsRun}
        now={now}
      />
    );
  };

  return (
    <View flex={1} bg="$background">
      <KeyboardFrame>
        <PageColumn kind="list" px={0} flex={1} pb="$3">
          <View flex={1} mb="$3" {...(framed ? frame : {})}>
            <FeedList
              feed={waiting.length > 0 ? { ...notes, items: notes.items ?? [] } : notes}
              newestAt="bottom"
              loading="Loading messages…"
              failed="Could not load messages"
              empty={{
                title: 'No messages yet',
                message: 'What you write here reaches every device on your tailnet.',
              }}
              countNew={(count) => `${count} new message${count === 1 ? '' : 's'}`}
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
