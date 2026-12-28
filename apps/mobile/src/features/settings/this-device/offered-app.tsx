import { t } from '@lingui/core/macro';
import { apiUrl, type ReleasedApp } from '@tsynapse/api';
import { Row, type RowIcon } from '@tsynapse/ui';
import { Linking } from 'react-native';

import { formatBytes } from '@/features/files/file-facts';
import { useHubAddress } from '@/hub/use-hub-address';

type OfferedAppProps = {
  readonly title: string;
  readonly icon: RowIcon;
  readonly app: ReleasedApp;
  readonly version: string;
};

export function OfferedApp({ title, icon, app, version }: OfferedAppProps) {
  const hubAddress = useHubAddress();
  const size = formatBytes(app.sizeBytes);
  const address = `${apiUrl(hubAddress)}/programs/${encodeURIComponent(app.name)}`;
  return (
    <Row
      title={title}
      detail={t`Version ${version}, ${size}`}
      icon={icon}
      trailing={null}
      onPress={() => void Linking.openURL(address)}
    />
  );
}
