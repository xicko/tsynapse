import type { Note } from '@tsynapse/api';
import { Trash2 } from '@tamagui/lucide-icons';
import { confirm } from '@tsynapse/ui';
import { memo } from 'react';

import { CopyButton } from '@/features/devices/copy-button';
import { timeInDay } from '@/time/format-time';

import { BinButton } from './bin-button';
import { NoteBubble } from './note-bubble';
import { useNoteMenu } from './note-menu';
import { useDeleteNote } from './notes-queries';

type NoteRowProps = {
  readonly note: Note;
  readonly sender: string | undefined;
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
  sender,
  own,
  startsRun,
  endsRun,
  now,
}: NoteRowProps) {
  const { id, body, deviceName, createdAt } = note;
  const deleteNote = useDeleteNote();

  const remove = async () => {
    const agreed = await confirm({
      title: 'Delete this note?',
      message: 'It disappears from every device.',
      confirmLabel: 'Delete',
      destroys: true,
    });
    if (agreed) deleteNote(id);
  };
  const removal = {
    name: 'delete',
    label: 'Delete',
    icon: Trash2,
    danger: true,
    run: () => void remove(),
  };
  const menu = useNoteMenu(body, [removal]);

  return (
    <NoteBubble
      body={body}
      own={own}
      sender={sender ?? firstLabel(deviceName)}
      startsRun={startsRun}
      endsRun={endsRun}
      foot={endsRun ? timeInDay(createdAt, now) : undefined}
      menu={menu}
      tools={
        <>
          <CopyButton iconOnly label="Copy note" text={body} />
          <BinButton label="Delete note" onPress={() => void remove()} />
        </>
      }
    />
  );
});
