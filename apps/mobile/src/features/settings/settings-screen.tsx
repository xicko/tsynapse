import { Activity, Globe, Palette, Server } from '@tamagui/lucide-icons';
import { Group, Row, Section } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Platform } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import { ScrollView, Text, YStack } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { useThemeStore } from '@/theme/theme-store';

import { AppActions } from './app-actions';
import { DesktopSettings } from './desktop-settings';
import { HubSettings } from './hub-settings';
import { LockSetting } from './lock-setting';

export function SettingsScreen() {
  const { theme, toggleTheme } = useThemeStore();
  return (
    <ScrollView bg="$background">
      <YStack width="100%" maxW={760} self="center" p="$4" pb="$8" gap="$5">
        <Section label="General">
          <Group>
            <Row
              title="Theme"
              label="Toggle Theme"
              icon={Palette}
              trailing={<Text color="$textMuted">{theme === 'dark' ? 'Dark' : 'Light'}</Text>}
              onPress={toggleTheme}
            />
            <Row
              title="Change Hub Address"
              icon={Globe}
              onPress={() => void SheetManager.show('hub-address-sheet')}
            />
            <Row title="Computers" icon={Server} onPress={() => router.push('/nodes')} />
            {tsynapseNative.services ? (
              <Row
                title="Background Services"
                icon={Activity}
                onPress={() => router.push('/services')}
              />
            ) : null}
          </Group>
        </Section>
        <HubSettings />
        <DesktopSettings />
        {Platform.OS === 'web' ? null : <LockSetting />}
        <AppActions />
      </YStack>
    </ScrollView>
  );
}
