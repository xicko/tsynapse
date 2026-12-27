import { t } from '@lingui/core/macro';
import type { Device, Note } from '@tsynapse/api';
import { Trash2 } from '@tamagui/lucide-icons';
import { IconButton } from '@tsynapse/ui';
import { memo } from 'react';

import { CopyButton } from '@/components/copy-button';
import { useAwaited } from '@/queries/awaited-parts';
import { timeInDay } from '@/time/format-time';
import { useClock } from '@/time/use-now';

import { firstLabel } from './first-label';
import { NoteBubble } from './note-bubble';
import { useNoteMenu } from './note-menu';
import { useDeleteNote } from './notes-queries';
import type { RoomBeside } from './room-beside';

type NoteRowProps = {
  readonly note: Note;
  readonly device: Device | undefined;
  readonly room: RoomBeside;
  readonly own: boolean;
  readonly awaitsSide: boolean;
  readonly recipient: string | undefined;
  readonly startsRun: boolean;
  readonly endsRun: boolean;
};

export const NoteRow = memo(function NoteRow({
  note,
  device,
  room,
  own,
  awaitsSide,
  recipient,
  startsRun,
  endsRun,
}: NoteRowProps) {
  const { id, body, deviceName, createdAt, deliveredAt } = note;
  useAwaited(awaitsSide);
  const time = useClock((now) => timeInDay(createdAt, now));
  const deleteNote = useDeleteNote();
  const remove = () => deleteNote(id);
  const removal = {
    name: 'delete',
    label: recipient === undefined ? t`Delete` : t`Delete for both`,
    icon: Trash2,
    danger: true,
    run: remove,
  };
  const waits = own && recipient !== undefined && !deliveredAt;
  const menu = useNoteMenu(body, [removal]);

  return (
    <NoteBubble
      body={body}
      own={own}
      sender={device?.displayName ?? firstLabel(deviceName)}
      device={device}
      room={room}
      startsRun={startsRun}
      endsRun={endsRun}
      foot={endsRun ? (waits ? t`Waiting for ${recipient} · ${time}` : time) : undefined}
      menu={menu}
      tools={
        <>
          <CopyButton iconOnly label={t`Copy message`} text={body} />
          <IconButton
            icon={Trash2}
            label={recipient === undefined ? t`Delete message` : t`Delete message for both`}
            onPress={remove}
          />
        </>
      }
    />
  );
});
