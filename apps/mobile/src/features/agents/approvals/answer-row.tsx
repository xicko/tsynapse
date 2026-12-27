import { oneOff } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { TimeLeft } from './time-left';

const leastWidth = oneOff(112, 'three fit beside each other on a phone');
const roomForThree = 1.2;

type AnswerRowProps = {
  readonly until: string;
  readonly first: ReactNode;
  readonly second: ReactNode;
};

export function AnswerRow({ until, first, second }: AnswerRowProps) {
  const isLarge = useWindowDimensions().fontScale > roomForThree;
  const place = { minW: leastWidth, maxW: '100%', grow: isLarge ? 1 : 0 } as const;
  return (
    <YStack gap="$2">
      {isLarge ? <TimeLeft until={until} text="center" /> : null}
      <XStack
        flexWrap={isLarge ? 'wrap' : 'nowrap'}
        items="center"
        justify="space-between"
        gap={isLarge ? '$2' : '$3'}
        minH="$true"
      >
        <View {...place}>{first}</View>
        {isLarge ? null : <TimeLeft until={until} flex={1} text="center" />}
        {second || !isLarge ? <View {...place}>{second}</View> : null}
      </XStack>
    </YStack>
  );
}
