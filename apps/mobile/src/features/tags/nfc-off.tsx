import { Nfc } from '@tamagui/lucide-icons';
import { Group, Reveal, Row } from '@tsynapse/ui';
import { tsynapseNative } from 'tsynapse-native';

import { useNfcIsOff } from './use-nfc';

export function NfcOff() {
  return (
    <Reveal open={useNfcIsOff()} inGap="$4">
      <Group>
        <Row
          title="NFC is off"
          problem="This phone feels no sticker. Press here to turn it on."
          icon={Nfc}
          onPress={() => tsynapseNative.tags?.openSettings()}
        />
      </Group>
    </Reveal>
  );
}
