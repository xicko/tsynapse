import { oneOff } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { TimeLeft } from './time-left';

const leastWidth = oneOff(112, 'three fit beside each other on a phone');
const largestText = 1.2;
const leastWindow = oneOff(356, 'three with long words fit beside each other');
const leastForThePhone = oneOff(420, 'the words that ask the phone are the longest');

type AnswerRowProps = {
  readonly until: string;
  readonly first: ReactNode;
  readonly second: ReactNode;
  readonly asksPhone?: boolean;
};

export function AnswerRow({ until, first, second, asksPhone = false }: AnswerRowProps) {
  const { fontScale, width } = useWindowDimensions();
  const least = asksPhone ? leastForThePhone : leastWindow;
  const isTight = fontScale > largestText || width < least * fontScale;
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
