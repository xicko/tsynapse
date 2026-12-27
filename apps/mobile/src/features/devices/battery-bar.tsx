import { t } from '@lingui/core/macro';
import type { Battery } from '@tsynapse/api';
import { ProgressBar, RowPicture, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { timeAgo } from '@/time/format-time';

import { batteryState, type BatteryState } from './battery-facts';
import { LevelMark } from './battery-mark';

const toneOf = { low: 'danger', good: 'calm', old: 'quiet' } as const;

function sentenceOf(battery: Battery, state: BatteryState, now: number): string {
  const { charging, holding, measuredAt } = battery;
  const measured = timeAgo(measuredAt, now);
  if (state === 'old') return t`Measured ${measured}`;
  if (holding) return t`Plugged in, held at this level · ${measured}`;
  return charging ? t`Charging · ${measured}` : t`Measured ${measured}`;
}

type BatteryBarProps = {
  readonly battery: Battery;
  readonly now: number;
};

export function BatteryBar({ battery, now }: BatteryBarProps) {
  const state = batteryState(battery, now);
  return (
    <YStack gap="$1.5" py="$1.5">
      <XStack items="center" gap="$2">
        <RowPicture icon="level" />
        <Text flex={1} fontSize="$3" color="$textMuted">{t`Level`}</Text>
        <LevelMark battery={battery} now={now} />
      </XStack>
      <ProgressBar percent={battery.level} tone={toneOf[state]} />
      <Text fontSize="$2" color="$textMuted">
        {sentenceOf(battery, state, now)}
      </Text>
    </YStack>
  );
}
