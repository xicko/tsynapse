import type { Battery } from '@tsynapse/api';
import { scale } from '@tsynapse/ui';
import {
  BatteryCharging,
  BatteryFull,
  BatteryLow,
  BatteryMedium,
  Plug,
} from '@tamagui/lucide-icons';
import { Text, XStack, YStack } from 'tamagui';

import { shortTime } from '@/time/format-time';

import { batteryState } from './battery-facts';

const halfLevel = 60;
const colors = { low: '$dangerText', good: '$color', old: '$textMuted' } as const;

const icons = {
  held: Plug,
  charging: BatteryCharging,
  low: BatteryLow,
  medium: BatteryMedium,
  full: BatteryFull,
} as const;

function fillOf({ level, charging, holding }: Battery, isLow: boolean): keyof typeof icons {
  if (holding) return 'held';
  if (charging) return 'charging';
  if (isLow) return 'low';
  return level > halfLevel ? 'full' : 'medium';
}

type BatteryMarkProps = {
  readonly battery: Battery;
  readonly now: number;
};

export function LevelMark({ battery, now }: BatteryMarkProps) {
  const state = batteryState(battery, now);
  const color = colors[state];
  const Icon = icons[fillOf(battery, state === 'low')];
  return (
    <XStack items="center" gap="$1">
      <Icon size={scale.icon.standard} color={color} />
      <Text fontSize="$2" fontWeight="500" fontVariant={['tabular-nums']} color={color}>
        {`${battery.level}%`}
      </Text>
    </XStack>
  );
}

export function BatteryMark({ battery, now }: BatteryMarkProps) {
  return (
    <YStack items="flex-end">
      <LevelMark battery={battery} now={now} />
      {batteryState(battery, now) === 'old' ? (
        <Text fontSize="$1" color="$textMuted">
          {shortTime(battery.measuredAt, now)}
        </Text>
      ) : null}
    </YStack>
  );
}
