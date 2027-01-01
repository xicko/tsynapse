import { t } from '@lingui/core/macro';
import type { MockLocation } from '@tsynapse/api';
import { Button, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { openScreen } from '@/features/services/open-screen';

import { useStart, useStop } from './mock-location-queries';
import { PanelTitle } from './panel-title';

type FailedPanelProps = {
  readonly name: string;
  readonly location: MockLocation;
  readonly isThisPhone: boolean;
};

const problems = {
  'not-allowed': t`The phone does not allow it yet`,
  'taken-away': t`The phone does not allow it any more`,
  'location-off': t`Location is off on the phone`,
  'no-answer': t`The phone did not answer`,
  other: t`The phone could not start it`,
} as const;

const aMinute = 60_000;
const mostMinutes = 24 * 60;

function minutesOf({ since, endsAt }: MockLocation): number {
  const minutes = Math.round((Date.parse(endsAt) - Date.parse(since)) / aMinute);
  return Math.min(mostMinutes, Math.max(1, minutes));
}

function adviceOn(isTakenAway: boolean, isHere: boolean): string {
  if (isTakenAway) {
    return isHere
      ? t`tsynapse is not the mock location app any more. Choose it again in the developer options.`
      : t`tsynapse is not the mock location app any more. On the phone, choose it again in the developer options.`;
  }
  return isHere
    ? t`Choose tsynapse as the mock location app in the developer options.`
    : t`On the phone, choose tsynapse as the mock location app in the developer options.`;
}

const wide = { flex: 1, flexBasis: 0, height: '$8' } as const;

export function FailedPanel({ name, location, isThisPhone }: FailedPanelProps) {
  const { deviceId, problem = 'other', points, metersPerSecond, repeat } = location;
  const start = useStart(deviceId);
  const stop = useStop(deviceId);
  const choice = isThisPhone ? tsynapseNative.mockLocation : null;
  const isRefused = problem === 'not-allowed' || problem === 'taken-away';
  return (
    <YStack gap="$3">
      <PanelTitle title={problems[problem]} detail={name} />
      {isRefused ? (
        <Text color="$textMuted">{adviceOn(problem === 'taken-away', choice !== null)}</Text>
      ) : null}
      {isRefused && choice ? (
        <Button
          look="primary"
          height="$8"
          onPress={() => openScreen(choice.openChoice)}
        >{t`Open developer options`}</Button>
      ) : null}
      <XStack gap="$3">
        <Button
          {...wide}
          look={isRefused && choice ? 'outline' : 'primary'}
          busy={start.isPending}
          onPress={() =>
            start.mutate({ points, metersPerSecond, repeat, minutes: minutesOf(location) })
          }
        >{t`Try again`}</Button>
        <Button
          {...wide}
          look="outline"
          busy={stop.isPending}
          onPress={() => stop.mutate()}
        >{t`Cancel`}</Button>
      </XStack>
    </YStack>
  );
}
