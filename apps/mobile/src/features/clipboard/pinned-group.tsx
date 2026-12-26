import { Group, Reveal } from '@tsynapse/ui';
import { Text, YStack } from 'tamagui';

import { usePins } from './pin-queries';
import { PinRow } from './pin-row';
import { useDeviceName } from './use-device-name';

export function PinnedGroup() {
  const { data: pins = [] } = usePins();
  const nameOf = useDeviceName();
  return (
    <Reveal open={pins.length > 0} inGap="$5">
      <YStack gap="$2">
        <Text role="heading" px="$1" fontSize="$2" fontWeight="600" color="$textMuted">
          Pinned
        </Text>
        <Group>
          {pins.map((pin) => (
            <PinRow key={pin.id} pin={pin} device={nameOf(pin)} />
          ))}
        </Group>
      </YStack>
    </Reveal>
  );
}
