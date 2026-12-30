import { t } from '@lingui/core/macro';
import type { Settings } from '@tsynapse/api';
import { Group, Reveal, Spoken, SwitchRow } from '@tsynapse/ui';
import { useState } from 'react';
import { View } from 'tamagui';
import { tsynapseNative, type PhoneClipboard } from 'tsynapse-native';

import { Hint } from '@/features/services/service-rows';

import { useSendCopies } from './use-send-copies';

type TakeCopiesRowProps = { readonly settings: Settings };

function TakingSwitch({
  clipboard,
  settings,
}: TakeCopiesRowProps & { readonly clipboard: PhoneClipboard }) {
  const picturesArrive = settings.clipboardPictures && settings.clipboardPicturesByThemselves;
  const [takes, setTakes] = useState(clipboard.takesCopies);
  const { sends, ask, isPending, problem } = useSendCopies(clipboard);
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
        <Reveal open={sends !== null}>
          <SwitchRow
            label={t`Send from this phone`}
            icon="send"
            hint={t`Copying a text is enough to send it`}
            value={sends === true}
            saving={isPending}
            disabled={isPending}
            onChange={ask}
          />
        </Reveal>
      </Group>
      <Reveal open={problem !== undefined} inGap="$2">
        <Spoken role="alert">
          <Hint>{problem}</Hint>
        </Spoken>
      </Reveal>
    </View>
  );
}

export function TakeCopiesRow({ settings }: TakeCopiesRowProps) {
  const { clipboard } = tsynapseNative;
  return clipboard ? <TakingSwitch clipboard={clipboard} settings={settings} /> : null;
}
