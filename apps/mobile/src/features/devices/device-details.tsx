import type { Device } from '@tsynapse/api';
import { Button, Name, Problem } from '@tsynapse/ui';
import { useState } from 'react';
import { ScrollView, Text, XStack, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { takesDropsFor } from '@/features/files/drop-anywhere/takes-drops';
import { useNode } from '@/features/nodes/nodes-queries';
import { ComputerCommands } from '@/features/jobs/computer-commands';
import { openAddress } from '@/features/notes/open-address';
import { fullTime, sinceTime, timeAgo } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { BatteryChart } from './battery/battery-chart';
import { BatteryBar } from './battery-bar';
import { ComputerSection } from './computer-section';
import { CopyButton } from './copy-button';
import { OnlineBadge } from './device-badges';
import { DeviceControls } from './device-controls';
import { isComputer, ownerOf, systemOf } from './device-facts';
import { keyWarning, machinesPage } from './device-key';
import { DeviceMark } from './device-mark';
import { DiskSection } from './disk-section';
import { FactFold, FactRow, FactSection } from './fact-section';
import { useIsOwn } from './history/use-is-own';
import { LostLineNote } from './lost-line-note';
import { NetworkSection } from './network-section';
import { SenderSection } from './sender-section';
import { TailnetSection } from './tailnet-section';
import { VitalSection } from './vitals/vital-section';
import { ReadinessSection } from './waking/readiness-section';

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

function KeyWarning({ device, now }: DeviceProps & { readonly now: number }) {
  const warning = keyWarning(device, now);
  if (!warning) return null;
  return (
    <YStack gap="$2">
      <Problem>{`${warning}. Sign in to Tailscale on this device again, or turn off key expiry for it.`}</Problem>
      <Button onPress={() => void openAddress(machinesPage)}>Open the Tailscale console</Button>
    </YStack>
  );
}

function Facts({ device, now }: DeviceProps & { readonly now: number }) {
  const hasOwnSection = useNode(device.id) !== undefined;
  const isOwn = useIsOwn(device);
  const { battery, facts } = device;
  return (
    <YStack gap="$5">
      <KeyWarning device={device} now={now} />
      <VitalSection device={device} />
      <DiskSection device={device} now={now} />
      <NetworkSection device={device} now={now} />
      <ReadinessSection device={device} now={now} />
      <FactSection title="Device">
        {facts?.model ? <FactRow canCopy label="Model" value={facts.model} /> : null}
        <FactRow label="System" value={systemOf(device)} />
        {facts?.chosenName ? <FactRow label="Calls itself" value={facts.chosenName} /> : null}
        {facts?.appVersion && !hasOwnSection ? (
          <FactRow label="tsynapse" value={facts.appVersion} />
        ) : null}
        <FactRow label="Last seen" value={lastSeen(device, now)} />
        {inUseSince ? <FactRow label="In use since" value={sinceTime(inUseSince, now)} /> : null}
      </FactSection>
      {battery || !isComputer(device) ? (
        <FactSection title="Battery">
          {battery ? (
            <BatteryBar battery={battery} now={now} />
          ) : (
            <FactRow label="Level" value="Not reported" />
          )}
          {battery && isOwn ? (
            <FactFold head="The last 7 days">
              <BatteryChart device={device} />
            </FactFold>
          ) : null}
        </FactSection>
      ) : null}
      <SenderSection device={device} now={now} />
      <TailnetSection device={device} now={now} />
    </YStack>
  );
}

export function DeviceDetails({ device }: DeviceProps) {
  const now = useNow();
  return (
    <ScrollView bg="$background" {...takesDropsFor(device.id)}>
      <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$4">
        <XStack items="center" gap="$3">
          <DeviceMark device={device} />
          <YStack flex={1} minW={0}>
            <Name role="heading" fontSize="$7" fontWeight="700" lineHeight="$7" letterSpacing="$7">
              {device.displayName}
            </Name>
            <Text fontSize="$2" color="$textMuted" numberOfLines={1}>
              {ownerOf(device)}
            </Text>
            {device.hostsHub ? (
              <Text fontSize="$2" color="$textMuted">
                The hub runs on this device, so it always stays on
              </Text>
            ) : null}
          </YStack>
          <OnlineBadge online={device.online} isInUse={device.inUseSince !== undefined} />
        </XStack>
        <LostLineNote device={device} />
        <DeviceControls device={device} />
        <ComputerCommands deviceId={device.id} now={now} />
        <ComputerSection device={device} now={now} />
        <Facts device={device} now={now} />
        <Fold head="Raw data">
          <RawDevice device={device} />
        </Fold>
      </PageColumn>
    </ScrollView>
  );
}
