import type { Note } from '@tsynapse/api';
import { Trash2 } from '@tamagui/lucide-icons';
import { Button, confirm } from '@tsynapse/ui';
import { memo, useState } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { CopyButton } from '@/features/devices/copy-button';
import { shortTime } from '@/time/format-time';

import { isLong, shownLines } from './note-text';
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
  const [open, setOpen] = useState(false);
  const { mutate, isPending } = useDeleteNote(id);
  const long = isLong(body);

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
    <YStack p="$4" gap="$2.5">
      <XStack justify="space-between" gap="$3">
        <Text
          flex={1}
          numberOfLines={1}
          fontSize="$1"
          color={own ? '$accentText' : '$textMuted'}
          fontWeight={own ? '700' : '400'}
        >
          {sender ?? firstLabel(deviceName)}
        </Text>
        <Text fontSize="$1" color="$textMuted">
          {shortTime(createdAt, now)}
        </Text>
      </XStack>
      <Text select="text" numberOfLines={long && !open ? shownLines : undefined}>
        {body}
      </Text>
      <XStack justify="flex-end" flexWrap="wrap" gap="$2">
        {long ? (
          <Button look="ghost" aria-expanded={open} onPress={() => setOpen(!open)}>
            {open ? 'Show less' : 'Show all'}
          </Button>
        ) : null}
        <Button
          look="ghost"
          width={44}
          p={0}
          aria-label="Delete note"
          busy={isPending}
          icon={Trash2}
          onPress={() => void remove()}
        />
        <CopyButton label="Copy all" text={body} />
      </XStack>
    </YStack>
  );
});
