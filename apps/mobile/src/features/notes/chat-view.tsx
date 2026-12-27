import { plural, t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Text } from '@tsynapse/ui';
import { useWindowDimensions } from 'react-native';
import { View } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';
import { useDraft } from '@/drafts/use-draft';
import { useHub } from '@/hub/hub-session';
import { KeyboardFrame } from '@/keyboard/keyboard-frame';
import { useContentSize, useHasDetails, useHasSidebar } from '@/navigation/layout-store';
import { FeedList } from '@/queries/feed-list';
import { useToldAsRead } from '@/reading/use-told-as-read';
import { useToday } from '@/time/use-now';

import { chatDraft } from './chat-draft';
import type { ChatPlace } from './chat-places';
import { NoteComposer } from './note-composer';
import { NoteRow } from './note-row';
import { noteRows, waitingRows, type NoteListRow } from './note-rows';
import { useNotes, useRemovedNotes } from './notes-queries';
import { roomBeside } from './room-beside';
import { useTellReceived } from './use-tell-received';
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

const reachOf = ({ deviceId, name }: ChatPlace) =>
  deviceId === undefined
    ? t`What you write here reaches every device on your tailnet.`
    : t`Only ${name} gets what you write here. The hub and its backups keep the text readable.`;

const whyNot = ({ device, name }: ChatPlace) =>
  device
    ? t`${name} cannot show messages yet. Open the tsynapse app there once.`
    : t`${name} is no longer on your tailnet.`;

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

type ChatViewProps = {
  readonly place: ChatPlace;
  readonly devices: readonly Device[];
  readonly ownId: string | undefined;
  readonly awaitsItself: boolean;
};

export function ChatView({ place, devices, ownId, awaitsItself }: ChatViewProps) {
  const { deviceId, name } = place;
  const { hubUrl } = useHub();
  const notes = useNotes(deviceId);
  const removed = useRemovedNotes();
  const draftName = chatDraft(deviceId);
  const { text, setText, keyFor } = useDraft(draftName);
  const unsent = useWaitingStore((state) => state.notes).filter((note) => note.hubUrl === hubUrl);
  const waiting = unsent.filter(({ recipientId }) => recipientId === deviceId);
  const sentAs = useWaitingStore((state) => state.sentAs);
  const today = useToday();
  useToldAsRead('note', notes.items, ownId, deviceId);
  useTellReceived(deviceId, notes.items);
  const framed = useHasSidebar();
  const isBesideList = useHasDetails();
  const room = roomBeside(useContentSize().width, useWindowDimensions().fontScale, framed);

  const send = (body: string) => {
    useWaitingStore.getState().add(hubUrl, body, deviceId, keyFor(body));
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
        own={note.deviceId === ownId}
        awaitsSide={awaitsItself}
        recipient={deviceId === undefined ? undefined : name}
        startsRun={startsRun}
        endsRun={endsRun}
      />
    );
  };

  return (
    <View flex={1} bg="$background">
      <KeyboardFrame>
        <PageColumn kind="list" px={0} flex={1} pb="$3">
          <View flex={1} mt={isBesideList ? pageEdge : 0} mb="$3" {...(framed ? frame : {})}>
            <FeedList
              feed={waiting.length > 0 ? { ...notes, items: notes.items ?? [] } : notes}
              newestAt="bottom"
              loading={t`Loading messages…`}
              failed={t`Could not load messages`}
              empty={{ title: t`No messages yet`, message: reachOf(place) }}
              countNew={(count) => plural(count, { one: '# new message', other: '# new messages' })}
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
          <View px={pageEdge}>
            {place.takesMessages ? (
              <NoteComposer
                draftName={draftName}
                text={text}
                full={unsent.length >= mostWaiting}
                onChange={setText}
                onSend={send}
              />
            ) : (
              <Text role="status" py="$3" text="center" fontSize="$2" color="$textMuted">
                {whyNot(place)}
              </Text>
            )}
          </View>
        </PageColumn>
      </KeyboardFrame>
    </View>
  );
}
