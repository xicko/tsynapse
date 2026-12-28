import { t } from '@lingui/core/macro';
import type { Settings } from '@tsynapse/api';
import { Group, SwitchRow } from '@tsynapse/ui';
import { useState } from 'react';
import { View } from 'tamagui';
import { tsynapseNative, type PhoneClipboard } from 'tsynapse-native';

type TakeCopiesRowProps = { readonly settings: Settings };

function TakingSwitch({
  clipboard,
  settings,
}: TakeCopiesRowProps & { readonly clipboard: PhoneClipboard }) {
  const picturesArrive = settings.clipboardPictures && settings.clipboardPicturesByThemselves;
  const [takes, setTakes] = useState(clipboard.takesCopies);
  const change = (enabled: boolean) => {
    clipboard.takeCopies(enabled);
    setTakes(clipboard.takesCopies());
  };
  return (
    <View pt="$3">
      <Group>
        <SwitchRow
          label={t`Copy to this phone`}
          icon="phone"
          hint={picturesArrive ? t`Pictures only on Wi-Fi, for an hour` : undefined}
          value={takes}
          onChange={change}
        />
      </Group>
    </View>
  );
}

export function TakeCopiesRow({ settings }: TakeCopiesRowProps) {
  const { clipboard } = tsynapseNative;
  return clipboard ? <TakingSwitch clipboard={clipboard} settings={settings} /> : null;
}
