import { apiUrl } from '@tsynapse/api';
import { Smartphone } from '@tamagui/lucide-icons';
import { Group, Row, Section } from '@tsynapse/ui';
import { Linking } from 'react-native';
import { Text } from 'tamagui';

import { formatBytes } from '@/features/files/file-facts';
import { useHubAddress } from '@/hub/use-hub-address';
import { useReleasedApps } from '@/releases/released-apps';

export function AndroidApp() {
  const hubAddress = useHubAddress();
  const { data } = useReleasedApps();
  const app = data?.apps?.find(({ os, bundle }) => os === 'android' && bundle === 'apk');
  if (!data || !app) return null;
  const address = `${apiUrl(hubAddress)}/programs/${encodeURIComponent(app.name)}`;
  return (
    <Section label="Android app">
      <Group>
        <Row
          title="Get the Android app"
          detail={`Version ${data.version}, ${formatBytes(app.sizeBytes)}`}
          icon={Smartphone}
          trailing={null}
          onPress={() => void Linking.openURL(address)}
        />
      </Group>
      <Text px="$1" fontSize="$2" color="$textMuted">
        Open this page on the phone, press here and install the file. Later versions install
        themselves.
      </Text>
    </Section>
  );
}
