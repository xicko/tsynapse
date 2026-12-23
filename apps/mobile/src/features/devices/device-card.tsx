import type { Device } from '@tsynapse/api';
import { SlidersHorizontal } from '@tamagui/lucide-icons';
import { Button, PlatformIcon } from '@tsynapse/ui';
import { Link } from 'expo-router';
import { Pressable } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import { Text, View, XStack, YStack } from 'tamagui';

import { BatteryBar } from './battery-bar';
import { Flag, OnlineBadge } from './device-badges';
import {
  adbAddress,
  formatAgo,
  isAndroid,
  isComputer,
  mainAddress,
  ownerOf,
  summaryOf,
} from './device-facts';
import { macAddressOf } from './mac-address';

function Fact({ label, value }: { readonly label: string; readonly value: string }) {
  return (
    <Text fontSize="$2" fontWeight="500">
      <Text fontSize="$2" fontWeight="400" color="$textMuted">
        {`${label}: `}
      </Text>
      {value}
    </Text>
  );
}

type DeviceCardProps = {
  readonly device: Device;
  readonly now: number;
};

function Overview({ device, now }: DeviceCardProps) {
  const { displayName, online, os, lastSeenAt, battery, config, current } = device;
  const macAddress = isComputer(device) ? macAddressOf(device) : undefined;
  return (
    <YStack gap="$2">
      <XStack items="center" gap="$4">
        <View width={24} height={24}>
          <PlatformIcon platform={os} />
        </View>
        <YStack flex={1}>
          <Text fontSize="$5" fontWeight="600" numberOfLines={1}>
            {displayName}
          </Text>
          <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
            {ownerOf(device)}
          </Text>
        </YStack>
        <OnlineBadge online={online} />
      </XStack>
      <XStack columnGap="$4" rowGap="$1" flexWrap="wrap">
        <Fact label="IP" value={mainAddress(device) ?? '—'} />
        <Fact label="OS" value={os || '—'} />
        {online ? null : <Fact label="Seen" value={formatAgo(lastSeenAt, now)} />}
        {isAndroid(device) ? <Fact label="ADB" value={adbAddress(device) ?? 'Not set'} /> : null}
        {macAddress ? <Fact label="MAC" value={macAddress} /> : null}
      </XStack>
      {battery ? <BatteryBar battery={battery} now={now} /> : null}
      {current || !config.batterySyncEnabled ? (
        <XStack gap="$2" flexWrap="wrap">
          {current ? <Flag label="This device" /> : null}
          {config.batterySyncEnabled ? null : <Flag label="Battery sync off" />}
        </XStack>
      ) : null}
    </YStack>
  );
}

export function DeviceCard({ device, now }: DeviceCardProps) {
  const { id, displayName } = device;
  return (
    <YStack
      grow={1}
      rounded="$5"
      p="$4"
      gap="$4"
      justify="space-between"
      bg="$surface"
      borderWidth={1}
      borderColor="$borderColor"
    >
      <Link href={{ pathname: '/devices/[deviceId]', params: { deviceId: id } }} asChild>
        <Pressable role="link" aria-label={`${summaryOf(device)}. Show details`}>
          <Overview device={device} now={now} />
        </Pressable>
      </Link>
      <Button
        icon={SlidersHorizontal}
        aria-label={`Control ${displayName}`}
        onPress={() =>
          void SheetManager.show('device-control-sheet', { payload: { deviceId: id } })
        }
      >
        Control
      </Button>
    </YStack>
  );
}
