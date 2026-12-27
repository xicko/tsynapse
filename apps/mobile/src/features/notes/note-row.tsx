import type { Device, Note } from '@tsynapse/api';
import { Trash2 } from '@tamagui/lucide-icons';
import { IconButton } from '@tsynapse/ui';
import { memo } from 'react';

import { CopyButton } from '@/features/devices/copy-button';
import { timeInDay } from '@/time/format-time';

import { NoteBubble } from './note-bubble';
import { useNoteMenu } from './note-menu';
import { useDeleteNote } from './notes-queries';
import type { RoomBeside } from './room-beside';

type NoteRowProps = {
  readonly note: Note;
  readonly device: Device | undefined;
  readonly room: RoomBeside;
  readonly own: boolean;
  readonly startsRun: boolean;
  readonly endsRun: boolean;
  readonly now: number;
};

function firstLabel(deviceName: string): string {
  return deviceName.split('.')[0] || 'Unknown device';
}

export const NoteRow = memo(function NoteRow({
  note,
  device,
  room,
  own,
  startsRun,
  endsRun,
  now,
}: NoteRowProps) {
  const { id, body, deviceName, createdAt } = note;
  const deleteNote = useDeleteNote();
  const remove = () => deleteNote(id);
  const removal = {
    name: 'delete',
    label: 'Delete',
    icon: Trash2,
    danger: true,
    run: remove,
  };
  const menu = useNoteMenu(body, [removal]);

  return (
    <NoteBubble
      body={body}
      own={own}
      sender={device?.displayName ?? firstLabel(deviceName)}
      device={device}
      room={own ? undefined : room}
      startsRun={startsRun}
      endsRun={endsRun}
      foot={endsRun ? timeInDay(createdAt, now) : undefined}
      menu={menu}
      tools={
        <>
          <CopyButton iconOnly label="Copy message" text={body} />
          <IconButton icon={Trash2} label="Delete message" onPress={remove} />
        </>
      }
    />
  );
});
