import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { PlatformIcon, Text } from '@tsynapse/ui';
import { XStack, YStack } from 'tamagui';

import { useTellMissing } from '@/queries/missing-parts';

import { useDevice } from './devices-queries';

type ComputerNameProps = {
  readonly deviceId: Device['id'];
  readonly summary: string | undefined;
};

export function ComputerName({ deviceId, summary }: ComputerNameProps) {
  const query = useDevice(deviceId);
  useTellMissing(query, t`name of the computer`);
  const device = query.data;
  return (
    <XStack items="center" gap="$3" minH="$true">
      <PlatformIcon platform={device?.os ?? ''} />
      <YStack flex={1} minW={0}>
        <Text role="heading" fontSize="$5" fontWeight="600" numberOfLines={1}>
          {device?.displayName ?? t`Computer`}
        </Text>
        {summary ? (
          <Text fontSize="$2" color="$textMuted">
            {summary}
          </Text>
        ) : null}
      </YStack>
    </XStack>
  );
}
