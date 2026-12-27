import type { Device } from '@tsynapse/api';
import { PlatformIcon } from '@tsynapse/ui';
import { Text, XStack, YStack } from 'tamagui';

import { useDevice } from './devices-queries';

type ComputerNameProps = {
  readonly deviceId: Device['id'];
  readonly summary: string | undefined;
};

export function ComputerName({ deviceId, summary }: ComputerNameProps) {
  const { data: device } = useDevice(deviceId);
  return (
    <XStack items="center" gap="$3" minH="$true">
      <PlatformIcon platform={device?.os ?? ''} />
      <YStack flex={1} minW={0}>
        <Text role="heading" fontSize="$5" fontWeight="600" numberOfLines={1}>
          {device?.displayName ?? 'Computer'}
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
