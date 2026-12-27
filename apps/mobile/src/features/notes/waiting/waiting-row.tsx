import { Pencil, Trash2 } from '@tamagui/lucide-icons';
import { Button, IconButton, Problem, showToast } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { CopyButton } from '@/features/devices/copy-button';

import { NoteBubble } from '../note-bubble';
import { useNoteMenu } from '../note-menu';
import type { RoomBeside } from '../room-beside';

import { useWaitingStore, type WaitingNote } from './waiting-store';

type WaitingRowProps = {
  readonly note: WaitingNote;
  readonly room: RoomBeside;
  readonly endsRun: boolean;
  readonly onEdit: (body: string) => void;
};

export function WaitingRow({ note, room, endsRun, onEdit }: WaitingRowProps) {
  const { id, body, problem } = note;
  const away = useWaitingStore((state) => state.away);
  const { remove, bringBack, tryAgain } = useWaitingStore.getState();

  const discard = () => {
    remove(id);
    showToast({
      title: 'Message discarded',
      action: { label: 'Undo', onPress: () => bringBack(note) },
    });
  };
  const edit = () => {
    onEdit(body);
    remove(id);
  };
  const others = [
    { name: 'edit', label: 'Edit', icon: Pencil, run: edit },
    {
      name: 'discard',
      label: 'Discard',
      icon: Trash2,
      danger: true,
      run: discard,
    },
  ];
  const menu = useNoteMenu(body, others);

  return (
    <NoteBubble
      body={body}
      own
      sender="You"
      room={room}
      startsRun={false}
      endsRun={endsRun || problem !== undefined}
      foot={endsRun && !problem ? (away ? 'Waiting for the hub' : 'Sending…') : undefined}
      menu={menu}
      tools={
        <>
          <CopyButton iconOnly label="Copy message" text={body} />
          <IconButton icon={Trash2} label="Discard message" onPress={discard} />
        </>
      }
    >
      {problem ? (
        <YStack items="flex-end" gap="$1">
          <Problem text="right">{`Not sent. ${problem}`}</Problem>
          <XStack gap="$2">
            <Button look="outline" onPress={edit}>
              Edit
            </Button>
            <Button onPress={() => tryAgain(id)}>Try again</Button>
          </XStack>
        </YStack>
      ) : null}
    </NoteBubble>
  );
}
