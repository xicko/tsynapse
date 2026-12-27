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
import { openOnTab } from '@/navigation/places';
import { ArrivesTogether } from '@/queries/arrives-together';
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
  const { choice, choose } = useThemeStore();
  const hasSidebar = useHasSidebar();
  return (
    <ArrivesTogether loading="Loading the settings…">
      <ScrollView bg="$background">
        <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
          <NeedsAttention />
          <Section label="General">
            <Group>
              <Row
                title="Change Hub Address"
                icon={Globe}
                onPress={() => void SheetManager.show('hub-address-sheet')}
              />
              <Row
                title="Connect Another Device"
                icon={QrCode}
                onPress={() => void SheetManager.show('add-device-sheet')}
              />
              <Row title="Computers" icon={Server} onPress={() => openOnTab('/nodes')} />
              <Row
                title="Agents"
                detail="What they may do, limits, and the message in the morning"
                icon={Bot}
                onPress={() => router.push('/settings/agents')}
              />
              {hasSidebar ? null : (
                <Row
                  title="Bottom Bar"
                  icon={PanelBottom}
                  onPress={() => void SheetManager.show('tab-order-sheet')}
                />
              )}
              <Row title="Hub" icon={HeartPulse} onPress={() => router.push('/hub')} />
              <Row
                title="Security"
                detail="New devices, logins, and who used a terminal or an agent"
                icon={ShieldCheck}
                onPress={() => router.push('/settings/security')}
              />
              {tsynapseNative.services ? (
                <Row
                  title="Background Services"
                  icon={Activity}
                  onPress={() => router.push('/services')}
                />
              ) : null}
              {canUseTags() ? (
                <Row
                  title="NFC Tags"
                  detail="Hold the phone on a sticker to wake a computer or run a job"
                  icon={Nfc}
                  onPress={() => router.push('/settings/tags')}
                />
              ) : null}
              <TrustedAppsRow />
              <PushMessagesRow />
            </Group>
            <View pt="$2">
              <ChoiceGroup label="Theme" choices={themes} selected={choice} onSelect={choose} />
            </View>
          </Section>
          <HubSettings />
          <BackupSection />
          <DesktopSettings />
          <AppVersion />
          {Platform.OS === 'web' && !findShell() ? <AndroidApp /> : null}
          {Platform.OS === 'web' ? null : <LockSetting />}
          <AppActions />
        </PageColumn>
      </ScrollView>
    </ArrivesTogether>
  );
}
