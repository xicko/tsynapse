import { Activity, Globe, Palette, Server } from '@tamagui/lucide-icons';
import { Section } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Platform } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import { Button, ScrollView, YGroup, YStack } from 'tamagui';
import { tsynapseNative } from 'tsynapse-native';

import { useThemeStore } from '@/theme/theme-store';

import { DesktopSettings } from './desktop-settings';
import { HubSettings } from './hub-settings';
import { LockSetting } from './lock-setting';

export function SettingsScreen() {
  const toggleTheme = useThemeStore((state) => state.toggleTheme);
  return (
    <ScrollView bg="$background">
      <YStack p="$3" gap="$4">
        <Section label="General">
          <YGroup gap="$0.5">
            <Button justify="flex-start" icon={Palette} onPress={toggleTheme}>
              Toggle Theme
            </Button>
            <Button
              justify="flex-start"
              icon={Globe}
              onPress={() => void SheetManager.show('hub-address-sheet')}
            >
              Change Hub Address
            </Button>
            <Button justify="flex-start" icon={Server} onPress={() => router.push('/nodes')}>
              Computers
            </Button>
            {tsynapseNative.services ? (
              <Button justify="flex-start" icon={Activity} onPress={() => router.push('/services')}>
                Background Services
              </Button>
            ) : null}
          </YGroup>
        </Section>
        <HubSettings />
        <DesktopSettings />
        {Platform.OS === 'web' ? null : <LockSetting />}
      </YStack>
    </ScrollView>
  );
}
