import { t } from '@lingui/core/macro';
import { Group, SwitchRow } from '@tsynapse/ui';
import { useState } from 'react';
import { View } from 'tamagui';
import { tsynapseNative, type PhoneClipboard } from 'tsynapse-native';

type TakeCopiesRowProps = { readonly withPictures: boolean };

function TakingSwitch({
  clipboard,
  withPictures,
}: TakeCopiesRowProps & { readonly clipboard: PhoneClipboard }) {
  const [takes, setTakes] = useState(clipboard.takesCopies);
  const change = (enabled: boolean) => {
    clipboard.takeCopies(enabled);
    setTakes(clipboard.takesCopies());
  };
  return (
    <View pt="$3">
      <Group>
        <SwitchRow
          label="Copy it to this phone, too"
          hint={withPictures ? 'Pictures only on Wi-Fi' : undefined}
          value={takes}
          onChange={change}
        />
      </Group>
    </View>
  );
}

export function TakeCopiesRow({ withPictures }: TakeCopiesRowProps) {
  const { clipboard } = tsynapseNative;
  return clipboard ? <TakingSwitch clipboard={clipboard} withPictures={withPictures} /> : null;
}
