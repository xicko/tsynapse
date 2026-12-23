import { ExternalLink, RefreshCcw } from '@tamagui/lucide-icons';
import { Group, Row, Section } from '@tsynapse/ui';
import { reloadAppAsync } from 'expo';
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
        <Row title="Reload" icon={RefreshCcw} trailing={null} onPress={reload} />
      </Group>
    </Section>
  );
}
