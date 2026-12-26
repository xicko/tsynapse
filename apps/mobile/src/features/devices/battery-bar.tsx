import type { Battery } from '@tsynapse/api';
import { Plug, Zap } from '@tamagui/lucide-icons';
import { Text, View, XStack } from 'tamagui';

import { shortTime } from '@/time/format-time';

import { batteryState } from './battery-facts';

const colorsOf = {
  low: { fill: '$dangerSurface', text: '$dangerText' },
  good: { fill: '$successSurface', text: '$successText' },
  old: { fill: '$control', text: '$textMuted' },
} as const;

type BatteryBarProps = {
  readonly battery: Battery;
  readonly now: number;
};

export function BatteryBar({ battery, now }: BatteryBarProps) {
  const { level, charging, holding, measuredAt } = battery;
  const colors = colorsOf[batteryState(battery, now)];
  return (
    <View rounded="$2" overflow="hidden" bg="$field">
      <View position="absolute" t={0} l={0} b={0} width={`${level}%`} bg={colors.fill} />
      <XStack items="center" flexWrap="wrap" gap="$2" px="$3" py="$2">
        <Text fontSize="$2" fontWeight="600" color={colors.text}>
          {level}%
        </Text>
        {holding ? (
          <>
            <Plug strokeWidth={1.4} size={14} aria-hidden />
            <Text fontSize="$1" color="$color">
              Held, plugged in
            </Text>
          </>
        ) : null}
        {charging && !holding ? <Zap strokeWidth={1.4} size={14} aria-label="Charging" /> : null}
        <Text fontSize="$1" color="$color">
          {shortTime(measuredAt, now)}
        </Text>
      </XStack>
    </View>
  );
}
