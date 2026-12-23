import { Button } from '@tsynapse/ui';
import { useState, type ReactNode } from 'react';
import { Text, XStack, YStack } from 'tamagui';

import { CopyButton } from '@/features/devices/copy-button';

import { isLong, shownLines } from './note-text';

type NoteCardProps = {
  readonly sender: string;
  readonly own: boolean;
  readonly state: string;
  readonly body: string;
  readonly problem?: string | undefined;
  readonly actions: ReactNode;
};

export function NoteCard({ sender, own, state, body, problem, actions }: NoteCardProps) {
  const [open, setOpen] = useState(false);
  const long = isLong(body);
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
          {sender}
        </Text>
        <Text fontSize="$1" color="$textMuted">
          {state}
        </Text>
      </XStack>
      <Text select="text" numberOfLines={long && !open ? shownLines : undefined}>
        {body}
      </Text>
      {problem ? (
        <Text role="alert" fontSize="$2" color="$dangerText">
          {problem}
        </Text>
      ) : null}
      <XStack justify="flex-end" flexWrap="wrap" gap="$2">
        {long ? (
          <Button look="ghost" aria-expanded={open} onPress={() => setOpen(!open)}>
            {open ? 'Show less' : 'Show all'}
          </Button>
        ) : null}
        {actions}
        <CopyButton label="Copy all" text={body} />
      </XStack>
    </YStack>
  );
}
