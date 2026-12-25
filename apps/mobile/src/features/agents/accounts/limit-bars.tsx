import type { AgentAccount } from '@tsynapse/api';
import { Text, View, XStack, YStack } from 'tamagui';

import { isNearlyFull } from '../steering/room';

import { limitShown, type LimitShown } from './limit-words';

const full = 100;

function LimitBar({ name, percent, used, note }: LimitShown) {
  const isFull = percent === full;
  const isClose = percent !== undefined && isNearlyFull(percent);
  const color = isFull ? '$dangerText' : isClose ? '$warningText' : '$color';
  return (
    <YStack gap="$1.5" flexBasis={220} grow={1} shrink={1} minW={0}>
      <XStack justify="space-between" gap="$3">
        <Text shrink={1} fontSize="$3">
          {name}
        </Text>
        <Text fontSize="$3" fontWeight="600" color={color} fontVariant={['tabular-nums']}>
          {used}
        </Text>
      </XStack>
      <View height={6} rounded="$round" bg="$borderColor" overflow="hidden" aria-hidden>
        <View
          height="100%"
          rounded="$round"
          width={`${percent ?? 0}%`}
          bg={isFull ? '$dangerText' : isClose ? '$warningText' : '$textMuted'}
        />
      </View>
      <Text fontSize="$2" color="$textMuted">
        {note}
      </Text>
    </YStack>
  );
}

type LimitBarsProps = { readonly limits: AgentAccount['limits']; readonly now: number };

export function LimitBars({ limits, now }: LimitBarsProps) {
  return (
    <XStack flexWrap="wrap" columnGap="$5" rowGap="$3">
      {limits.map((limit) => (
        <LimitBar key={limit.name} {...limitShown(limit, now)} />
      ))}
    </XStack>
  );
}
