import type { Battery } from '@tsynapse/api';
import { Zap } from '@tamagui/lucide-icons';
import { Text, View, XStack } from 'tamagui';

import { formatAgo } from './device-facts';

const recentFor = 2 * 24 * 60 * 60_000;
const lowLevel = 30;

function colorsOf({ level, measuredAt }: Battery, now: number) {
  if (now - Date.parse(measuredAt) >= recentFor)
    return { fill: '$blue5', text: '$blue11' } as const;
  if (level > lowLevel) return { fill: '$green5', text: '$green11' } as const;
  return { fill: '$red5', text: '$red11' } as const;
}

type BatteryBarProps = {
  readonly battery: Battery;
  readonly now: number;
};

export function BatteryBar({ battery, now }: BatteryBarProps) {
  const { level, charging, measuredAt } = battery;
  const colors = colorsOf(battery, now);
  return (
    <View rounded="$2" overflow="hidden" bg="$color2">
      <View
        position="absolute"
        t={0}
        l={0}
        b={0}
        width={`${level}%`}
        bg={colors.fill}
        opacity={0.35}
      />
      <XStack items="center" flexWrap="wrap" gap="$2" px="$3" py="$2">
        <Text fontSize="$2" fontWeight="600" color={colors.text}>
          {level}%
        </Text>
        {charging ? <Zap strokeWidth={1.4} size={14} aria-label="Charging" /> : null}
        <Text fontSize="$1" color="$color11">
          {`${new Date(measuredAt).toLocaleTimeString()} (${formatAgo(measuredAt, now)})`}
        </Text>
      </XStack>
    </View>
  );
}
