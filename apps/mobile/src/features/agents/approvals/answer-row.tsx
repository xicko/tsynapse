import { oneOff } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { TimeLeft } from './time-left';

const leastWidth = oneOff(112, 'three fit beside each other on a phone');
const largestText = 1.2;
const leastWindow = oneOff(356, 'three with long words fit beside each other');

type AnswerRowProps = {
  readonly until: string;
  readonly first: ReactNode;
  readonly second: ReactNode;
};

export function AnswerRow({ until, first, second }: AnswerRowProps) {
  const { fontScale, width } = useWindowDimensions();
  const isTight = fontScale > largestText || width < leastWindow * fontScale;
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
