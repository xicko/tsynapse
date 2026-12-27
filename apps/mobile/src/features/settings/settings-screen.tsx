import { t } from '@lingui/core/macro';
import { Group, Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { ScrollView } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { HubRow } from '@/features/hub-status/hub-row';
import { ArrivesTogether } from '@/queries/arrives-together';

import { thisDevice } from './this-device/this-device';

export function SettingsScreen() {
  return (
    <ArrivesTogether loading={t`Loading the settings…`}>
      <ScrollView bg="$background">
        <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
          <Group>
            <Row {...thisDevice()} onPress={() => router.push('/settings/this-device')} />
            <Row
              title={t`Messages`}
              detail={t`What rings, and how loud`}
              icon="notifications"
              onPress={() => router.push('/settings/messages')}
            />
            <Row
              title={t`Agents`}
              detail={t`What they may do by themselves`}
              icon="agents"
              onPress={() => router.push('/settings/agents')}
            />
          </Group>
          <Group>
            <HubRow />
            <Row
              title={t`Security`}
              detail={t`Logins and new devices`}
              icon="security"
              onPress={() => router.push('/settings/security')}
            />
            <Row
              title={t`About`}
              detail={t`Version and licenses`}
              icon="version"
              onPress={() => router.push('/settings/about')}
            />
          </Group>
        </PageColumn>
      </ScrollView>
    </ArrivesTogether>
  );
}
