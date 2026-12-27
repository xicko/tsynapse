import { ChevronDown, ChevronUp } from '@tamagui/lucide-icons';
import { Button, Reveal, scale, Swap } from '@tsynapse/ui';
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
      <Text fontSize="$2" fontWeight="600" color={urgent ? '$warningText' : '$textMuted'}>
        {title}
      </Text>
    </Swap>
  ) : null;
  return (
    <YStack p="$1" rounded="$4" borderWidth="$line.hairline" borderColor="$borderColor">
      {words ? (
        <View role="status">
          {folds ? (
            <Button
              look="ghost"
              height="auto"
              minH="$true"
              px="$2"
              py="$1"
              justify="flex-start"
              aria-label={`${open ? 'Hide' : 'Show'} them. ${title}`}
              aria-expanded={open}
              onPress={() => setWanted(!open)}
            >
              <XStack flex={1} minW={0} items="center" gap="$2">
                <View grow={1} shrink={1} flexBasis={0} minW={0}>
                  {words}
                </View>
                <Chevron size={scale.icon.standard} color="$textMuted" />
              </XStack>
            </Button>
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
