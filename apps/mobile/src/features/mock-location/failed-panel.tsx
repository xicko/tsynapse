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
  readonly minutes: number;
};

const problems = {
  'not-allowed': t`The phone does not allow it yet`,
  'location-off': t`Location is off on the phone`,
  'no-answer': t`The phone did not answer`,
  other: t`The phone could not start it`,
} as const;

const wide = { flex: 1, flexBasis: 0, height: '$8' } as const;

export function FailedPanel({ name, location, isThisPhone, minutes }: FailedPanelProps) {
  const { deviceId, problem = 'other', points, metersPerSecond, repeat } = location;
  const start = useStart(deviceId);
  const stop = useStop(deviceId);
  const choice = isThisPhone ? tsynapseNative.mockLocation : null;
  const isRefused = problem === 'not-allowed';
  return (
    <YStack gap="$3">
      <PanelTitle title={problems[problem]} detail={name} />
      {isRefused ? (
        <Text color="$textMuted">
          {choice
            ? t`Choose tsynapse as the mock location app in the developer options.`
            : t`On the phone, choose tsynapse as the mock location app in the developer options.`}
        </Text>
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
          look={isRefused && choice ? 'secondary' : 'primary'}
          busy={start.isPending}
          onPress={() => start.mutate({ points, metersPerSecond, repeat, minutes })}
        >{t`Try again`}</Button>
        <Button {...wide} busy={stop.isPending} onPress={() => stop.mutate()}>{t`Cancel`}</Button>
      </XStack>
    </YStack>
  );
}
