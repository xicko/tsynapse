import { t } from '@lingui/core/macro';
import { Group, Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Linking, Platform } from 'react-native';
import { ScrollView } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { findShell } from '@/desktop/shell';
import { canUseTags } from '@/features/tags/use-nfc';
import { useHasSidebar } from '@/navigation/layout-store';
import { openSheet } from '@/sheets/open-sheet';

import { DesktopSettings } from '../desktop-settings';

import { AndroidApp } from './android-app';
import { LinuxApp } from './linux-app';
import { LockSetting } from './lock-setting';
import { LookSettings } from './look-settings';

const isBrowser = Platform.OS === 'web';

function BarRow() {
  return (
    <Row title={t`Bottom bar`} icon="bottomBar" onPress={() => void openSheet('tab-order-sheet')} />
  );
}

function PhoneRows() {
  return (
    <>
      {tsynapseNative.services ? (
        <Row
          title={t`Background services`}
          icon="services"
          onPress={() => router.push('/services')}
        />
      ) : null}
      {canUseTags() ? (
        <Row title={t`NFC tags`} icon="tags" onPress={() => router.push('/settings/tags')} />
      ) : null}
      <Row
        title={t`Permissions of this app`}
        icon="permission"
        onPress={() => void Linking.openSettings()}
      />
    </>
  );
}

export function ThisDeviceScreen() {
  const hasBar = !useHasSidebar();
  return (
    <ScrollView bg="$background">
      <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
        {hasBar || !isBrowser ? (
          <Group>
            {hasBar ? <BarRow /> : null}
            {isBrowser ? null : <PhoneRows />}
          </Group>
        ) : null}
        <LookSettings />
        {isBrowser ? null : <LockSetting />}
        <DesktopSettings />
        {isBrowser && !findShell() ? (
          <>
            <LinuxApp />
            <AndroidApp />
          </>
        ) : null}
      </PageColumn>
    </ScrollView>
  );
}
