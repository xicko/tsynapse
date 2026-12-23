import type { Device } from '@tsynapse/api';
import { Button } from '@tsynapse/ui';
import { useState } from 'react';
import { H4, ScrollView, Text, XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge } from '@/components/page-column';
import { fullTime, timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { BatteryBar } from './battery-bar';
import { CopyButton } from './copy-button';
import { OnlineBadge } from './device-badges';
import { DeviceControls } from './device-controls';
import { adbAddress, isAndroid, isComputer, ownerOf, systemOf } from './device-facts';
import { DeviceMark } from './device-mark';
import { FactRow, FactSection } from './fact-section';
import { macAddressOf, originOfMacAddress } from './mac-address';
import { SenderSection } from './sender-section';

type DeviceProps = { readonly device: Device };

function lastSeen({ online, lastSeenAt }: Device, now: number): string {
  if (online) return 'Online now';
  return lastSeenAt ? `${fullTime(lastSeenAt, now)} (${timeAgo(lastSeenAt, now)})` : 'Never';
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
  const { config, battery, keyExpiresAt, facts } = device;
  return (
    <YStack gap="$5">
      <FactSection title="Device">
        {facts?.model ? <FactRow canCopy label="Model" value={facts.model} /> : null}
        <FactRow label="System" value={systemOf(device)} />
        {facts?.chosenName ? <FactRow label="Calls itself" value={facts.chosenName} /> : null}
        {facts?.appVersion ? <FactRow label="tsynapse" value={facts.appVersion} /> : null}
      </FactSection>
      <FactSection title="Battery">
        {battery ? <BatteryBar battery={battery} now={now} /> : null}
        <FactRow
          label={battery ? 'Sync' : 'Level'}
          value={battery ? (config.batterySyncEnabled ? 'On' : 'Off') : 'Not reported'}
        />
      </FactSection>
      <SenderSection device={device} now={now} />
      <FactSection title="Identity">
        <FactRow canCopy label="Tailscale name" value={device.name} />
        <FactRow canCopy label="Hostname" value={device.hostname} />
        <FactRow canCopy label="ID" value={device.id} />
        <FactRow label="Owner" value={device.ownerLogin} />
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
        <FactRow label="Last seen" value={lastSeen(device, now)} />
        <FactRow label="Key expires" value={keyExpiresAt ? fullTime(keyExpiresAt, now) : 'Never'} />
      </FactSection>
    </YStack>
  );
}

export function DeviceDetails({ device }: DeviceProps) {
  const [raw, setRaw] = useState(false);
  return (
    <ScrollView bg="$background">
      <PageColumn kind="text" pt={pageEdge} pb="$8" gap="$4">
        <XStack items="center" gap="$3">
          <DeviceMark device={device} />
          <YStack flex={1}>
            <H4 numberOfLines={2}>{device.displayName}</H4>
            <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
              {ownerOf(device)}
            </Text>
          </YStack>
          <OnlineBadge online={device.online} />
        </XStack>
        <DeviceControls device={device} />
        <Facts device={device} />
        <Button look="ghost" aria-expanded={raw} onPress={() => setRaw(!raw)}>
          {raw ? 'Hide raw data' : 'Show raw data'}
        </Button>
        {raw ? <RawDevice device={device} /> : null}
      </PageColumn>
    </ScrollView>
  );
}
