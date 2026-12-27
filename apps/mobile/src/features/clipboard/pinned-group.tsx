import { t } from '@lingui/core/macro';
import { Group, Reveal, Text } from '@tsynapse/ui';
import { YStack } from 'tamagui';

import { useTellMissing } from '@/queries/missing-parts';

import { usePins } from './pin-queries';
import { PinRow } from './pin-row';
import { useDeviceName } from './use-device-name';

export function PinnedGroup() {
  const query = usePins();
  const { data: pins = [] } = query;
  useTellMissing(query, t`pinned texts`);
  const nameOf = useDeviceName();
  return (
    <Reveal open={pins.length > 0} inGap="$5">
      <YStack gap="$2">
        <Text
          role="heading"
          px="$1"
          fontSize="$2"
          fontWeight="600"
          color="$textMuted"
        >{t`Pinned`}</Text>
        <Group>
          {pins.map((pin) => (
            <PinRow key={pin.id} pin={pin} device={nameOf(pin)} />
          ))}
        </Group>
      </YStack>
    </Reveal>
  );
}
