import { t } from '@lingui/core/macro';
import { PenLine, Pencil, Trash2 } from '@tamagui/lucide-icons';
import { Button, IconButton, Problem, showToast } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { QuietButton } from '@/components/quiet-button';
import { CopyButton } from '@/components/copy-button';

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
      title: t`Message discarded`,
      action: { label: t`Undo`, onPress: () => bringBack(note) },
    });
  };
  const edit = () => {
    onEdit(body);
    remove(id);
  };
  const others = [
    { name: 'edit', label: t`Edit`, icon: Pencil, run: edit },
    {
      name: 'discard',
      label: t`Discard`,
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
      sender={t`You`}
      room={room}
      startsRun={false}
      endsRun={endsRun || problem !== undefined}
      foot={endsRun && !problem ? (away ? t`Waiting for the hub` : t`Sending…`) : undefined}
      menu={menu}
      tools={
        <>
          <CopyButton iconOnly label={t`Copy message`} text={body} />
          <IconButton icon={Trash2} label={t`Discard message`} onPress={discard} />
        </>
      }
    >
      {problem ? (
        <YStack items="flex-end" gap="$1">
          <Problem text="right">{t`Not sent. ${problem}`}</Problem>
          <XStack gap="$2">
            <Button look="outline" icon={PenLine} onPress={edit}>
              {t`Edit`}
            </Button>
            <Button onPress={() => tryAgain(id)}>{t`Try again`}</Button>
          </XStack>
        </YStack>
      ) : null}
    </NoteBubble>
  );
}
