import { t } from '@lingui/core/macro';
import { Row } from '@tsynapse/ui';
import { tsynapseNative, type PhoneClipboard } from 'tsynapse-native';

import { useTrustedApps } from './trusted-apps';
import { openTrustedApps } from './trusted-apps-sheet';

function AppsRow({ clipboard }: { readonly clipboard: PhoneClipboard }) {
  const { apps } = useTrustedApps(clipboard);
  if (apps.length === 0) return null;
  return (
    <Row
      title={t`Send without asking`}
      detail={apps.map(({ name }) => name).join(', ')}
      icon="clipboard"
      onPress={openTrustedApps}
    />
  );
}

export function TrustedAppsRow() {
  const { clipboard } = tsynapseNative;
  return clipboard ? <AppsRow clipboard={clipboard} /> : null;
}
