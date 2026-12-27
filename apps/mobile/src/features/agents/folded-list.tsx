import { t } from '@lingui/core/macro';
import { Reveal, Spoken, Swap, Text } from '@tsynapse/ui';
import { FoldHead } from '@tsynapse/ui/show/fold';
import { useState, type ReactNode } from 'react';
import { View, YStack } from 'tamagui';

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
      <Text fontSize="$2" fontWeight="600" color={urgent ? '$warningText' : '$textMuted'}>
        {title}
      </Text>
    </Swap>
  ) : null;
  return (
    <YStack p="$1" rounded="$4" borderWidth="$line.hairline" borderColor="$borderColor">
      {words ? (
        <Spoken role="status">
          {folds ? (
            <FoldHead
              open={open}
              name={open ? t`Hide them. ${title}` : t`Show them. ${title}`}
              onToggle={setWanted}
            >
              {words}
            </FoldHead>
          ) : (
            <View px="$2" pt="$1" pb="$1">
              {words}
            </View>
          )}
        </Spoken>
      ) : null}
      <Reveal open={open} follows>
        <YStack gap="$1">{children}</YStack>
      </Reveal>
    </YStack>
  );
}
