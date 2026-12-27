import { t } from '@lingui/core/macro';
import { Group, Reveal, Row } from '@tsynapse/ui';
import { tsynapseNative } from 'tsynapse-native';

import { useNfcIsOff } from './use-nfc';

export function NfcOff() {
  return (
    <Reveal open={useNfcIsOff()} inGap="$4">
      <Group>
        <Row
          title={t`NFC is off`}
          problem={t`Press here to turn it on`}
          icon="tags"
          onPress={() => tsynapseNative.tags?.openSettings()}
        />
      </Group>
    </Reveal>
  );
}
