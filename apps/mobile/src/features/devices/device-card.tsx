import type { Device } from '@tsynapse/api';
import { SlidersHorizontal } from '@tamagui/lucide-icons';
import { PlatformIcon } from '@tsynapse/ui';
import { Link } from 'expo-router';
import { Pressable } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import { Button, Text, View, XStack, YStack } from 'tamagui';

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

function Fact({ label, value }: { readonly label: string; readonly value: string }) {
  return (
    <Text fontSize="$2" fontWeight="500">
      <Text fontSize="$2" fontWeight="400" color="$color9">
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
  return (
    <YStack gap="$2">
      <XStack items="center" gap="$3">
        <View width={24} height={24}>
          <PlatformIcon platform={os} />
        </View>
        <YStack flex={1}>
          <Text fontSize="$5" fontWeight="600" numberOfLines={1}>
            {displayName}
          </Text>
          <Text fontSize="$2" color="$color10" numberOfLines={1}>
            {ownerOf(device)}
          </Text>
        </YStack>
        <OnlineBadge online={online} />
      </XStack>
      <XStack columnGap="$3" rowGap="$1" flexWrap="wrap">
        <Fact label="IP" value={mainAddress(device) ?? '—'} />
        <Fact label="OS" value={os || '—'} />
        {online ? null : <Fact label="Seen" value={formatAgo(lastSeenAt, now)} />}
        {isAndroid(device) ? <Fact label="ADB" value={adbAddress(device) ?? 'Not set'} /> : null}
        {isComputer(device) && config.macAddress ? (
          <Fact label="MAC" value={config.macAddress} />
        ) : null}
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
  const { id, displayName, online } = device;
  return (
    <YStack
      grow={1}
      rounded="$4"
      p="$3"
      gap="$4"
      justify="space-between"
      bg="$color1"
      borderWidth={1}
      borderColor="$borderColor"
      opacity={online ? 1 : 0.8}
      hoverStyle={{ opacity: 1 }}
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
