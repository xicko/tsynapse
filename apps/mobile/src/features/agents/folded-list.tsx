import { Reveal, Swap } from '@tsynapse/ui';
import { FoldHead } from '@tsynapse/ui/show/fold';
import { useState, type ReactNode } from 'react';
import { Text, View, YStack } from 'tamagui';

type FoldedListProps = {
  readonly title: string | undefined;
  readonly count: number;
  readonly urgent?: boolean;
  readonly children: ReactNode;
};

export function FoldedList({ title, count, urgent = false, children }: FoldedListProps) {
  const [wanted, setWanted] = useState<boolean>();
  const folds = count > 1 && title !== undefined;
  const open = !folds || (wanted ?? urgent);
  const words = title ? (
    <Swap at={title}>
      <Text
        text="left"
        fontSize="$2"
        fontWeight="600"
        color={urgent ? '$warningText' : '$textMuted'}
      >
        {title}
      </Text>
    </Swap>
  ) : null;
  return (
    <YStack p="$1" rounded="$4" borderWidth={1} borderColor="$borderColor">
      {words ? (
        <View role="status">
          {folds ? (
            <FoldHead
              open={open}
              name={`${open ? 'Hide' : 'Show'} them. ${title}`}
              onToggle={setWanted}
            >
              {words}
            </FoldHead>
          ) : (
            <View px="$2" pt="$1" pb="$1">
              {words}
            </View>
          )}
        </View>
      ) : null}
      <Reveal open={open} follows>
        <YStack gap="$1">{children}</YStack>
      </Reveal>
    </YStack>
  );
}
