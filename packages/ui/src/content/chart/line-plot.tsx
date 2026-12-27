import { View as PlainView } from 'react-native';
import { View, XStack } from 'tamagui';

import type { Plan } from './plan';
import { Drawing, Levels, Marks, Times } from './plot';
import { Reader } from './reader';

const timeRunsToTheRight = { direction: 'ltr' } as const;

type LinePlotProps = {
  readonly label: string;
  readonly said: string;
  readonly plan: Plan;
  readonly width: number;
  readonly height: number;
  readonly index: number;
  readonly isRead: boolean;
  readonly format: (value: number) => string;
  readonly onRead: (index: number | undefined) => void;
  readonly onWidth: (width: number) => void;
};

export function LinePlot({
  label,
  said,
  plan,
  width,
  height,
  index,
  isRead,
  format,
  onRead,
  onWidth,
}: LinePlotProps) {
  const size = { plan, width, height };
  return (
    <PlainView style={timeRunsToTheRight}>
      <XStack>
        <Levels plan={plan} format={format} />
        <View flex={1} minW="$0" onLayout={({ nativeEvent }) => onWidth(nativeEvent.layout.width)}>
          <Reader
            label={label}
            said={said}
            places={plan.places}
            index={index}
            height={height}
            onRead={onRead}
          >
            <Drawing {...size} />
            <Marks {...size} index={index} isRead={isRead} />
          </Reader>
          <View mt="$1" height="$5" aria-hidden>
            <Times plan={plan} width={width} />
          </View>
        </View>
      </XStack>
    </PlainView>
  );
}
