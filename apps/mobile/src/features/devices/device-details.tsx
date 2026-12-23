import type { Device } from '@tsynapse/api';
import { SlidersHorizontal } from '@tamagui/lucide-icons';
import { Button, PlatformIcon } from '@tsynapse/ui';
import { useState } from 'react';
import { SheetManager } from 'react-native-actions-sheet';
import { H4, ScrollView, Text, XStack, YStack } from 'tamagui';

import { BatteryBar } from './battery-bar';
import { CopyButton } from './copy-button';
import { OnlineBadge } from './device-badges';
import { adbAddress, formatAgo, isAndroid, isComputer, ownerOf } from './device-facts';
import { FactRow, FactSection } from './fact-section';
import { macAddressOf, originOfMacAddress } from './mac-address';
import { SenderSection } from './sender-section';
import { useNow } from './use-now';

type DeviceProps = { readonly device: Device };

function formatDate(time: string | undefined): string | undefined {
  return time === undefined ? undefined : new Date(time).toLocaleString();
}

function RawDevice({ device }: DeviceProps) {
  const text = JSON.stringify(device, null, 2);
  return (
    <YStack gap="$3">
      <CopyButton label="Copy" text={text} />
      <Text fontSize="$2" color="$color" select="text">
        {text}
      </Text>
    </YStack>
  );
}

function MacAddress({ device }: DeviceProps) {
  const address = macAddressOf(device);
  const origin = originOfMacAddress(device);
  return (
    <>
      <FactRow
        canCopy={address !== undefined}
        label="MAC address"
        value={address ?? 'Not known yet'}
      />
      {origin ? <FactRow label="MAC address from" value={origin} /> : null}
    </>
  );
}

function Facts({ device }: DeviceProps) {
  const now = useNow();
  const { config, battery, lastSeenAt, keyExpiresAt, online } = device;
  return (
    <YStack gap="$5">
      <FactSection title="Battery">
        {battery ? <BatteryBar battery={battery} now={now} /> : null}
        <FactRow
          label={battery ? 'Sync' : 'Level'}
          value={battery ? (config.batterySyncEnabled ? 'On' : 'Off') : 'Not reported'}
        />
      </FactSection>
      <SenderSection device={device} now={now} />
      <FactSection title="Identity">
        <FactRow canCopy label="Name" value={device.name} />
        <FactRow canCopy label="Hostname" value={device.hostname} />
        <FactRow canCopy label="ID" value={device.id} />
        <FactRow label="Owner" value={device.ownerLogin} />
        <FactRow label="OS" value={device.os} />
        {device.tags.length > 0 ? <FactRow label="Tags" value={device.tags.join(', ')} /> : null}
      </FactSection>
      <FactSection title="Network">
        {device.addresses.map((address) => (
          <FactRow
            key={address}
            canCopy
            label={address.includes(':') ? 'IPv6' : 'IPv4'}
            value={address}
          />
        ))}
        {isAndroid(device) ? (
          <FactRow
            canCopy={adbAddress(device) !== undefined}
            label="ADB"
            value={adbAddress(device) ?? 'Not set'}
          />
        ) : null}
        {isComputer(device) ? <MacAddress device={device} /> : null}
      </FactSection>
      <FactSection title="Status">
        <FactRow label="Last seen" value={online ? 'Online now' : formatAgo(lastSeenAt, now)} />
        <FactRow label="Last seen at" value={formatDate(lastSeenAt)} />
        <FactRow label="Key expires" value={formatDate(keyExpiresAt) ?? 'Never'} />
      </FactSection>
    </YStack>
  );
}

export function DeviceDetails({ device }: DeviceProps) {
  const [raw, setRaw] = useState(false);
  return (
    <ScrollView bg="$background">
      <YStack width="100%" maxW={760} self="center" p="$4" pb="$8" gap="$4">
        <XStack items="center" gap="$3">
          <PlatformIcon platform={device.os} size={28} />
          <YStack flex={1}>
            <H4 numberOfLines={2}>{device.displayName}</H4>
            <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
              {ownerOf(device)}
            </Text>
          </YStack>
          <OnlineBadge online={device.online} />
        </XStack>
        <XStack gap="$3">
          <Button
            flex={1}
            icon={SlidersHorizontal}
            onPress={() =>
              void SheetManager.show('device-control-sheet', {
                payload: { deviceId: device.id, fromDetails: true },
              })
            }
          >
            Control
          </Button>
          <Button aria-label={raw ? 'Show formatted' : 'Show raw'} onPress={() => setRaw(!raw)}>
            {raw ? 'Formatted' : 'Raw'}
          </Button>
        </XStack>
        {raw ? <RawDevice device={device} /> : <Facts device={device} />}
      </YStack>
    </ScrollView>
  );
}
