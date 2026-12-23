import { KeyboardAvoidingView } from 'react-native-keyboard-controller';
import { View } from 'tamagui';

import { FeedList, readingWidth } from '@/queries/feed-list';
import { useTailnetDevices } from '@/queries/use-tailnet-devices';
import { useNow } from '@/time/use-now';

import { NoteComposer } from './note-composer';
import { NoteRow } from './note-row';
import { useNotes } from './notes-queries';

export function NotesScreen() {
  const notes = useNotes();
  const { current, devices } = useTailnetDevices();
  const now = useNow();
  return (
    <View flex={1} px="$3" pb="$3" bg="$background">
      <KeyboardAvoidingView
        automaticOffset
        behavior="padding"
        style={{ flex: 1, width: '100%', maxWidth: readingWidth, alignSelf: 'center' }}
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
            feed={notes}
            newestAt="bottom"
            loading="Loading notes…"
            failed="Could not load notes"
            empty={{
              title: 'No notes yet',
              message: 'What you write here reaches every device on your tailnet.',
            }}
            countNew={(waiting) => `${waiting} new note${waiting === 1 ? '' : 's'}`}
            gap={0}
            rowsOf={(items) => items}
            keyOf={({ id }) => id}
            renderRow={(note) => (
              <NoteRow
                note={note}
                sender={devices.find(({ id }) => id === note.deviceId)?.displayName}
                own={note.deviceId === current?.id}
                now={now}
              />
            )}
          />
        </View>
        <NoteComposer onSent={notes.showNewest} />
      </KeyboardAvoidingView>
    </View>
  );
}
