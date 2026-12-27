import { t } from '@lingui/core/macro';
import { apiUrl } from '@tsynapse/api';
import { Group, Row, Section, Text } from '@tsynapse/ui';
import { Linking } from 'react-native';

import { formatBytes } from '@/features/files/file-facts';
import { useHubAddress } from '@/hub/use-hub-address';
import { useReleasedApps } from '@/releases/released-apps';

export function AndroidApp() {
  const hubAddress = useHubAddress();
  const { data } = useReleasedApps();
  const app = data?.apps?.find(({ os, bundle }) => os === 'android' && bundle === 'apk');
  if (!data || !app) return null;
  const { version } = data;
  const size = formatBytes(app.sizeBytes);
  const address = `${apiUrl(hubAddress)}/programs/${encodeURIComponent(app.name)}`;
  return (
    <Section label={t`Android app`}>
      <Group>
        <Row
          title={t`Get the Android app`}
          detail={t`Version ${version}, ${size}`}
          icon="phone"
          trailing={null}
          onPress={() => void Linking.openURL(address)}
        />
      </Group>
      <Text px="$1" fontSize="$2" color="$textMuted">
        {t`Open this page on the phone and install the file.`}
      </Text>
    </Section>
  );
}
