import { Text, View, XStack, YStack } from 'tamagui';

import { isNearlyFull } from './room';

type MeterProps = { readonly name: string; readonly percent: number; readonly note: string };

export function Meter({ name, percent, note }: MeterProps) {
  return (
    <YStack gap="$2" px="$1">
      <XStack justify="space-between" gap="$3">
        <Text shrink={1} minW={0}>
          {name}
        </Text>
        <Text shrink={0} color="$textMuted" fontVariant={['tabular-nums']}>
          {`${percent}% used`}
        </Text>
      </XStack>
      <View height={6} rounded="$round" bg="$borderColor" overflow="hidden" aria-hidden>
        <View
          height="100%"
          rounded="$round"
          width={`${percent}%`}
          bg={isNearlyFull(percent) ? '$warningText' : '$textMuted'}
        />
      </View>
      <Text fontSize="$2" color="$textMuted">
        {note}
      </Text>
    </YStack>
  );
}
