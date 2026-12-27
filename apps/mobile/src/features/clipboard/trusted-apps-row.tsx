import { t } from '@lingui/core/macro';
import { Reveal, Row } from '@tsynapse/ui';
import { tsynapseNative, type PhoneClipboard } from 'tsynapse-native';

import { useTrustedApps } from './trusted-apps';
import { openTrustedApps } from './trusted-apps-sheet';

function AppsRow({ clipboard }: { readonly clipboard: PhoneClipboard }) {
  const { apps } = useTrustedApps(clipboard);
  return (
    <Reveal open={apps.length > 0}>
      <Row
        title={t`Send without asking`}
        detail={apps.map(({ name }) => name).join(', ')}
        icon="allowed"
        onPress={openTrustedApps}
      />
    </Reveal>
  );
}

export function TrustedAppsRow() {
  const { clipboard } = tsynapseNative;
  return clipboard ? <AppsRow clipboard={clipboard} /> : null;
}
