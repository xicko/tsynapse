import { Group, Row, Section } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Linking, Platform } from 'react-native';

import { reload } from './reload';

export function AppActions() {
  return (
    <Section label="App">
      <Group>
        {Platform.OS === 'web' ? null : (
          <Row
            title="Permissions of this app"
            icon="permission"
            onPress={() => void Linking.openSettings()}
          />
        )}
        <Row
          title="Components"
          icon="components"
          onPress={() => router.push('/settings/components')}
        />
        <Row title="Licenses" icon="licenses" onPress={() => router.push('/settings/licenses')} />
        <Row title="Reload" icon="restart" trailing={null} onPress={reload} />
      </Group>
    </Section>
  );
}
