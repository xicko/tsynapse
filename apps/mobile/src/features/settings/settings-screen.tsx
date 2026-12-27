import {
  Activity,
  Bot,
  Globe,
  HeartPulse,
  Nfc,
  PanelBottom,
  QrCode,
  ShieldCheck,
} from '@tamagui/lucide-icons';
import { ChoiceGroup, Group, Row, Section } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Platform } from 'react-native';
import { ScrollView, View } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { findShell } from '@/desktop/shell';
import { TrustedAppsRow } from '@/features/clipboard/trusted-apps-row';
import { NeedsAttention } from '@/features/problems/needs-attention';
import { canUseTags } from '@/features/tags/use-nfc';
import { useHasSidebar } from '@/navigation/layout-store';
import { ArrivesTogether } from '@/queries/arrives-together';
import { openSheet } from '@/sheets/open-sheet';
import { useThemeStore } from '@/theme/theme-store';

import { AndroidApp } from './android-app';
import { AppActions } from './app-actions';
import { AppVersion } from './app-version';
import { BackupSection } from './backups/backup-section';
import { DesktopSettings } from './desktop-settings';
import { HubSettings } from './hub-settings';
import { LockSetting } from './lock-setting';
import { PushMessagesRow } from './push-messages-row';

const themes = [
  { value: 'system', label: 'System' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
] as const;

export function SettingsScreen() {
  return (
    <ArrivesTogether loading="Loading the settings…">
      <Settings />
    </ArrivesTogether>
  );
}

function Settings() {
  const choice = useThemeStore((state) => state.choice);
  const choose = useThemeStore((state) => state.choose);
  const hasSidebar = useHasSidebar();
  return (
    <ScrollView bg="$background">
      <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
        <NeedsAttention onlyIf="in time" />
        <Section label="General">
          <Group>
            <Row
              title="Change hub address"
              icon={Globe}
              onPress={() => void openSheet('hub-address-sheet')}
            />
            <Row
              title="Connect another device"
              icon={QrCode}
              onPress={() => void openSheet('add-device-sheet')}
            />
            <Row title="Agents" icon={Bot} onPress={() => router.push('/settings/agents')} />
            {hasSidebar ? null : (
              <Row
                title="Bottom bar"
                icon={PanelBottom}
                onPress={() => void openSheet('tab-order-sheet')}
              />
            )}
            <Row title="Hub" icon={HeartPulse} onPress={() => router.push('/hub')} />
            <Row
              title="Security"
              icon={ShieldCheck}
              onPress={() => router.push('/settings/security')}
            />
            {tsynapseNative.services ? (
              <Row
                title="Background services"
                icon={Activity}
                onPress={() => router.push('/services')}
              />
            ) : null}
            {canUseTags() ? (
              <Row title="NFC tags" icon={Nfc} onPress={() => router.push('/settings/tags')} />
            ) : null}
            <TrustedAppsRow />
            <PushMessagesRow />
          </Group>
          <View pt="$2">
            <ChoiceGroup label="Theme" choices={themes} selected={choice} onSelect={choose} />
          </View>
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
