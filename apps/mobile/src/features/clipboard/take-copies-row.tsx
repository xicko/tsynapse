import { Group, SwitchRow } from '@tsynapse/ui';
import { useState } from 'react';
import { View } from 'tamagui';
import { tsynapseNative, type PhoneClipboard } from 'tsynapse-native';

function TakingSwitch({ clipboard }: { readonly clipboard: PhoneClipboard }) {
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
          hint={
            takes
              ? 'What you copy elsewhere is ready to paste here'
              : 'Off. What you copy elsewhere is only in the list'
          }
          value={takes}
          onChange={change}
        />
      </Group>
    </View>
  );
}

export function TakeCopiesRow() {
  const { clipboard } = tsynapseNative;
  return clipboard ? <TakingSwitch clipboard={clipboard} /> : null;
}
