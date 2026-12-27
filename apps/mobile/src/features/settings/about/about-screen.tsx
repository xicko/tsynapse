import { t } from '@lingui/core/macro';
import { Group, Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { ScrollView } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';

import { reload } from '../reload';

import { AppVersion } from './app-version';
import { DesktopAppVersion } from './desktop-update';

export function AboutScreen() {
  return (
    <ScrollView bg="$background">
      <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
        <AppVersion />
        <DesktopAppVersion />
        <Group>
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
      </PageColumn>
    </ScrollView>
  );
}
