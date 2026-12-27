import { ExternalLink, RefreshCcw, Scale, Shapes } from '@tamagui/lucide-icons';
import { Group, Row, Section } from '@tsynapse/ui';
import { reloadAppAsync } from 'expo';
import { router } from 'expo-router';
import { Linking, Platform } from 'react-native';

function reload() {
  if (Platform.OS === 'web') window.location.reload();
  else void reloadAppAsync();
}

export function AppActions() {
  return (
    <Section label="App">
      <Group>
        {Platform.OS === 'web' ? null : (
          <Row
            title="Permissions of this app"
            icon={ExternalLink}
            onPress={() => void Linking.openSettings()}
          />
        )}
        <Row title="Components" icon={Shapes} onPress={() => router.push('/settings/components')} />
        <Row title="Licenses" icon={Scale} onPress={() => router.push('/settings/licenses')} />
        <Row title="Reload" icon={RefreshCcw} trailing={null} onPress={reload} />
      </Group>
    </Section>
  );
}
