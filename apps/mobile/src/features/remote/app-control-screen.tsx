import type { Device } from '@tsynapse/api';
import { ExternalLink, Info, RefreshCcw, SlidersHorizontal } from '@tamagui/lucide-icons';
import { Button, EmptyState, PlatformIcon, Section } from '@tsynapse/ui';
import { reloadAppAsync } from 'expo';
import { router } from 'expo-router';
import { Linking, Platform } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import { ScrollView, Text, XStack, YGroup, YStack } from 'tamagui';

import { BatteryBar } from '@/features/devices/battery-bar';
import { ConfigSwitches } from '@/features/devices/config-switches';
import { OnlineBadge } from '@/features/devices/device-badges';
import { mainAddress } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';
import { useNow } from '@/features/devices/use-now';
import { QueryView } from '@/queries/query-view';

function reload() {
  if (Platform.OS === 'web') window.location.reload();
  else void reloadAppAsync();
}

function ThisDevice({ device }: { readonly device: Device }) {
  const now = useNow();
  return (
    <Section label="This device">
      <YStack gap="$3" p="$3" rounded="$4" borderWidth={1} borderColor="$borderColor">
        <XStack items="center" gap="$3">
          <PlatformIcon platform={device.os} />
          <YStack flex={1}>
            <Text fontWeight="600" numberOfLines={1}>
              {device.displayName}
            </Text>
            <Text fontSize="$2" color="$textMuted">
              {mainAddress(device)}
            </Text>
          </YStack>
          <OnlineBadge online={device.online} />
        </XStack>
        {device.battery ? <BatteryBar battery={device.battery} now={now} /> : null}
        <ConfigSwitches device={device} />
      </YStack>
      <YGroup gap="$0.5">
        <Button
          justify="flex-start"
          icon={Info}
          onPress={() =>
            router.push({ pathname: '/devices/[deviceId]', params: { deviceId: device.id } })
          }
        >
          Details
        </Button>
        <Button
          justify="flex-start"
          icon={SlidersHorizontal}
          onPress={() =>
            void SheetManager.show('device-control-sheet', { payload: { deviceId: device.id } })
          }
        >
          Control
        </Button>
      </YGroup>
    </Section>
  );
}

function AppActions() {
  return (
    <Section label="App">
      <YGroup gap="$0.5">
        {Platform.OS === 'web' ? null : (
          <Button
            justify="flex-start"
            icon={ExternalLink}
            onPress={() => void Linking.openSettings()}
          >
            Open app settings
          </Button>
        )}
        <Button justify="flex-start" icon={RefreshCcw} onPress={reload}>
          Reload
        </Button>
      </YGroup>
    </Section>
  );
}

export function AppControlScreen() {
  const query = useDevices();
  return (
    <ScrollView bg="$background">
      <YStack width="100%" maxW={760} self="center" p="$3" gap="$4">
        <QueryView
          query={query}
          loading="Fetching this device…"
          failed="Failed to load this device"
        >
          {(devices) => {
            const device = devices.find(({ current }) => current);
            return device ? (
              <ThisDevice device={device} />
            ) : (
              <EmptyState
                title="This device is not listed yet"
                message="The hub adds a new device within a minute."
              />
            );
          }}
        </QueryView>
        <AppActions />
      </YStack>
    </ScrollView>
  );
}
