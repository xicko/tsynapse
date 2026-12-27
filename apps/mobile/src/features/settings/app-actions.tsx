import { t } from '@lingui/core/macro';
import { Group, Row, Section } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Linking, Platform } from 'react-native';

import { reload } from './reload';

export function AppActions() {
  return (
    <Section label={t`App`}>
      <Group>
        {Platform.OS === 'web' ? null : (
          <Row
            title={t`Permissions of this app`}
            icon="permission"
            onPress={() => void Linking.openSettings()}
          />
        )}
        <Row
          title={t`Components`}
          icon="components"
          onPress={() => router.push('/settings/components')}
        />
        <Row
          title={t`Licenses`}
          icon="licenses"
          onPress={() => router.push('/settings/licenses')}
        />
        <Row title={t`Reload`} icon="restart" trailing={null} onPress={reload} />
      </Group>
    </Section>
  );
}
