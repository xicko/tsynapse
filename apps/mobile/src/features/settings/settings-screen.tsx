import { t } from '@lingui/core/macro';
import { ChoiceGroup, Group, Row, Section } from '@tsynapse/ui';
import { ColorSpots } from '@tsynapse/ui/choices/color-spots';
import { router } from 'expo-router';
import { Platform } from 'react-native';
import { ScrollView, YStack } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { findShell } from '@/desktop/shell';
import { HubRow } from '@/features/hub-status/hub-row';
import { canUseTags } from '@/features/tags/use-nfc';
import { useHasSidebar } from '@/navigation/layout-store';
import { ArrivesTogether } from '@/queries/arrives-together';
import { openSheet } from '@/sheets/open-sheet';
import { colorChoices, useThemeStore } from '@/theme/theme-store';

import { AndroidApp } from './android-app';
import { AppActions } from './app-actions';
import { AppVersion } from './app-version';
import { DesktopSettings } from './desktop-settings';
import { LanguageSetting } from './language-setting';
import { LockSetting } from './lock-setting';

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
        <Section label={t`General`}>
          <Group>
            <HubRow />
            <Row
              title={t`Messages`}
              icon="notifications"
              onPress={() => router.push('/settings/messages')}
            />
            <Row title={t`Agents`} icon="agents" onPress={() => router.push('/settings/agents')} />
            {hasSidebar ? null : (
              <Row
                title={t`Bottom bar`}
                icon="bottomBar"
                onPress={() => void openSheet('tab-order-sheet')}
              />
            )}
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
        <DesktopSettings />
        <AppVersion />
        {Platform.OS === 'web' && !findShell() ? <AndroidApp /> : null}
        {Platform.OS === 'web' ? null : <LockSetting />}
        <AppActions />
      </PageColumn>
    </ScrollView>
  );
}
