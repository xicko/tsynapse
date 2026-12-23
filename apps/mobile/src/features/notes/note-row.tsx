import type { Note } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';
import { memo } from 'react';

import { shortTime } from '@/time/format-time';

import { BinButton } from './bin-button';
import { NoteCard } from './note-card';
import { useDeleteNote } from './notes-queries';

type NoteRowProps = {
  readonly note: Note;
  readonly sender: string | undefined;
  readonly own: boolean;
  readonly now: number;
};

function firstLabel(deviceName: string): string {
  return deviceName.split('.')[0] || 'Unknown device';
}

export const NoteRow = memo(function NoteRow({ note, sender, own, now }: NoteRowProps) {
  const { id, body, deviceName, createdAt } = note;
  const { mutate, isPending } = useDeleteNote(id);

  const remove = async () => {
    const agreed = await confirm({
      title: 'Delete this note?',
      message: 'It disappears from every device.',
      confirmLabel: 'Delete',
      destroys: true,
    });
    if (agreed) mutate();
  };

  return (
    <NoteCard
      sender={sender ?? firstLabel(deviceName)}
      own={own}
      state={shortTime(createdAt, now)}
      body={body}
      actions={<BinButton label="Delete note" busy={isPending} onPress={() => void remove()} />}
    />
  );
});
