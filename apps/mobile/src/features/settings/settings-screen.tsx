import { t } from '@lingui/core/macro';
import { ChoiceGroup, Group, Row, Section } from '@tsynapse/ui';
import { ColorSpots } from '@tsynapse/ui/choices/color-spots';
import { router } from 'expo-router';
import { Platform } from 'react-native';
import { ScrollView, YStack } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { findShell } from '@/desktop/shell';
import { TrustedAppsRow } from '@/features/clipboard/trusted-apps-row';
import { NeedsAttention } from '@/features/problems/needs-attention';
import { canUseTags } from '@/features/tags/use-nfc';
import { useHasSidebar } from '@/navigation/layout-store';
import { ArrivesTogether } from '@/queries/arrives-together';
import { openSheet } from '@/sheets/open-sheet';
import { colorChoices, useThemeStore } from '@/theme/theme-store';

import { AndroidApp } from './android-app';
import { AppActions } from './app-actions';
import { AppVersion } from './app-version';
import { BackupSection } from './backups/backup-section';
import { DesktopSettings } from './desktop-settings';
import { HubSettings } from './hub-settings';
import { LanguageSetting } from './language-setting';
import { LockSetting } from './lock-setting';
import { PushMessagesRow } from './push-messages-row';

const themes = [
  { value: 'system', label: t`System` },
  { value: 'light', label: t`Light` },
  { value: 'dark', label: t`Dark` },
] as const;

export function SettingsScreen() {
  return (
    <ArrivesTogether loading={t`Loading the settings…`}>
      <Settings />
    </ArrivesTogether>
  );
}

function Settings() {
  const choice = useThemeStore((state) => state.choice);
  const choose = useThemeStore((state) => state.choose);
  const color = useThemeStore((state) => state.color);
  const chooseColor = useThemeStore((state) => state.chooseColor);
  const hasSidebar = useHasSidebar();
  return (
    <ScrollView bg="$background">
      <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
        <NeedsAttention onlyIf="in time" />
        <Section label={t`General`}>
          <Group>
            <Row
              title={t`Change hub address`}
              icon="address"
              onPress={() => void openSheet('hub-address-sheet')}
            />
            <Row
              title={t`Connect another device`}
              icon="qrCode"
              onPress={() => void openSheet('add-device-sheet')}
            />
            <Row title={t`Agents`} icon="agents" onPress={() => router.push('/settings/agents')} />
            {hasSidebar ? null : (
              <Row
                title={t`Bottom bar`}
                icon="bottomBar"
                onPress={() => void openSheet('tab-order-sheet')}
              />
            )}
            <Row title={t`Hub`} icon="hub" onPress={() => router.push('/hub')} />
            <Row
              title={t`Security`}
              icon="security"
              onPress={() => router.push('/settings/security')}
            />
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
            <TrustedAppsRow />
            <PushMessagesRow />
          </Group>
          <YStack pt="$2" gap="$3">
            <ChoiceGroup label={t`Theme`} choices={themes} selected={choice} onSelect={choose} />
            <ColorSpots
              label={t`Color`}
              choices={colorChoices}
              selected={color}
              onSelect={chooseColor}
            />
            <LanguageSetting />
          </YStack>
        </Section>
        <NeedsAttention onlyIf="late" />
        <HubSettings />
        <BackupSection />
        <DesktopSettings />
        <AppVersion />
        {Platform.OS === 'web' && !findShell() ? <AndroidApp /> : null}
        {Platform.OS === 'web' ? null : <LockSetting />}
        <AppActions />
      </PageColumn>
    </ScrollView>
  );
}
