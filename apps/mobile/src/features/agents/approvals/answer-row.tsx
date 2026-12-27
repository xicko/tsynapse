import { oneOff } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { TimeLeft } from './time-left';

const leastWidth = oneOff(112, 'three fit beside each other on a phone');
const usualLetters = 1.2;
const roomForThree = 340;

type AnswerRowProps = {
  readonly until: string;
  readonly first: ReactNode;
  readonly second: ReactNode;
};

export function AnswerRow({ until, first, second }: AnswerRowProps) {
  const { width, fontScale } = useWindowDimensions();
  const isTight = fontScale > usualLetters || width / fontScale < roomForThree;
  const place = { minW: leastWidth, maxW: '100%', grow: isTight ? 1 : 0 } as const;
  return (
    <YStack gap="$2">
      {isTight ? <TimeLeft until={until} text="center" /> : null}
      <XStack
        flexWrap={isTight ? 'wrap' : 'nowrap'}
        items="center"
        justify="space-between"
        gap={isTight ? '$2' : '$3'}
        minH="$true"
      >
        <View {...place}>{first}</View>
        {isTight ? null : <TimeLeft until={until} flex={1} text="center" />}
        {second || !isTight ? <View {...place}>{second}</View> : null}
      </XStack>
    </YStack>
  );
}
