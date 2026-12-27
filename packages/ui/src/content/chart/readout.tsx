import { View, XStack, YStack } from 'tamagui';

import { Name } from '../../components/name';

import { colorOf, type Line, type Moment } from './points';
import { Text } from '../../components/text';

type ReadoutProps = {
  readonly when: string;
  readonly lines: readonly Line[];
  readonly moment: Moment;
  readonly format: (value: number) => string;
};

const unknown = '–';

export function Readout({ when, lines, moment, format }: ReadoutProps) {
  return (
    <YStack flex={1} minW="$0" gap="$1" aria-hidden>
      <Text fontSize="$1" color="$textMuted" fontVariant={['tabular-nums']}>
        {when}
      </Text>
      <XStack flexWrap="wrap" columnGap="$5" rowGap="$2">
        {lines.map(({ name }, index) => {
          const value = moment.values[index];
          return (
            <YStack key={index} maxW="100%">
              <Text fontSize="$5" fontWeight="600" fontVariant={['tabular-nums']}>
                {value === undefined ? unknown : format(value)}
              </Text>
              <XStack items="center" gap="$1.5">
                {lines.length > 1 ? (
                  <View width="$3" height="$1" rounded="$1" shrink={0} bg={`$${colorOf(index)}`} />
                ) : null}
                <View shrink={1}>
                  <Name fontSize="$2" color="$textMuted" lines={2}>
                    {name}
                  </Name>
                </View>
              </XStack>
            </YStack>
          );
        })}
      </XStack>
    </YStack>
  );
}

export function inWords({ when, lines, moment, format }: ReadoutProps): string {
  return [
    when,
    ...lines.flatMap(({ name }, index) => {
      const value = moment.values[index];
      return value === undefined ? [] : [`${name} ${format(value)}`];
    }),
  ].join(', ');
}
