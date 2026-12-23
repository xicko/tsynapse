import type { Note } from '@tsynapse/api';
import { KeyboardAvoidingView } from 'react-native-keyboard-controller';
import { View } from 'tamagui';

import { columnStyle } from '@/components/page-column';
import { useDraft } from '@/drafts/use-draft';
import { useHub } from '@/hub/hub-session';
import { FeedList } from '@/queries/feed-list';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { useNow } from '@/time/use-now';

import { NoteComposer } from './note-composer';
import { NoteRow } from './note-row';
import { useNotes } from './notes-queries';
import { WaitingRow } from './waiting/waiting-row';
import { mostWaiting, useWaitingStore, type WaitingNote } from './waiting/waiting-store';

type Row = { readonly id: string } & ({ readonly waiting: WaitingNote } | { readonly note: Note });

export function NotesScreen() {
  const { hubUrl } = useHub();
  const notes = useNotes();
  const { text, setText } = useDraft('note');
  const waiting = useWaitingStore((state) => state.notes).filter((note) => note.hubUrl === hubUrl);
  const { current, devices } = useTailnetDevices();
  const now = useNow();
  const rowsOf = (items: readonly Note[]): readonly Row[] => [
    ...waiting.map((note) => ({ id: note.id, waiting: note })).reverse(),
    ...items.map((note) => ({ id: note.id, note })),
  ];
  const send = (body: string) => {
    useWaitingStore.getState().add(hubUrl, body);
    setText('');
    notes.showNewest();
  };

  return (
    <View flex={1} pb="$3" bg="$background">
      <KeyboardAvoidingView
        automaticOffset
        behavior="padding"
        style={{ ...columnStyle('list'), flex: 1 }}
      >
        <View
          flex={1}
          mb="$4"
          rounded="$5"
          borderWidth={1}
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
            countNew={(waiting) => `${waiting} new note${waiting === 1 ? '' : 's'}`}
            gap={0}
            rowsOf={rowsOf}
            keyOf={({ id }) => id}
            renderRow={(row) =>
              'waiting' in row ? (
                <WaitingRow
                  note={row.waiting}
                  sender={current?.displayName}
                  onEdit={(body) => setText(text ? `${body}\n${text}` : body)}
                />
              ) : (
                <NoteRow
                  note={row.note}
                  sender={devices.find(({ id }) => id === row.note.deviceId)?.displayName}
                  own={row.note.deviceId === current?.id}
                  now={now}
                />
              )
            }
          />
        </View>
        <NoteComposer
          text={text}
          full={waiting.length >= mostWaiting}
          onChange={setText}
          onSend={send}
        />
      </KeyboardAvoidingView>
    </View>
  );
}
