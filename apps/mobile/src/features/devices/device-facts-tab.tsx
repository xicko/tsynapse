import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Text } from '@tsynapse/ui';
import { Fold } from '@tsynapse/ui/show/fold';
import { YStack } from 'tamagui';

import { CopyButton } from '@/components/copy-button';
import { useNode } from '@/features/nodes/nodes-queries';
import { fullTime, sinceTime, spanUntil, timeAgo } from '@/time/format-time';

import { systemOf } from './device-facts';
import { isOld } from './disk-facts';
import { FactRow, FactSection } from './fact-section';
import { NetworkSection } from './network-section';
import { SenderSection } from './sender-section';
import { TailnetSection } from './tailnet-section';
import { ReadinessSection } from './waking/readiness-section';

type DeviceProps = { readonly device: Device };

function lastSeen({ online, lastSeenAt }: Device, now: number): string {
  if (online) return t`Online now`;
  return lastSeenAt ? `${fullTime(lastSeenAt, now)} (${timeAgo(lastSeenAt, now)})` : t`Never`;
}

function RawDevice({ device }: DeviceProps) {
  const text = JSON.stringify(device, null, 2);
  return (
    <YStack gap="$3">
      <CopyButton label={t`Copy`} text={text} />
      <Text fontSize="$2" color="$color" select="text">
        {text}
      </Text>
    </YStack>
  );
}

export function DeviceFactsTab({ device, now }: DeviceProps & { readonly now: number }) {
  const hasOwnSection = useNode(device.id) !== undefined;
  const { facts, inUseSince, online, phoneState } = device;
  const isStillOn = online && phoneState && !isOld({ disksAt: phoneState.measuredAt }, now);
  return (
    <YStack gap="$5">
      <FactSection title={t`Device`}>
        {facts?.model ? (
          <FactRow
            canCopy
            label={t({ message: 'Model', context: 'the model of a device' })}
            icon="model"
            value={facts.model}
          />
        ) : null}
        <FactRow label={t`System`} icon="system" value={systemOf(device)} />
        {facts?.chosenName ? (
          <FactRow label={t`Its own name`} icon="rename" value={facts.chosenName} />
        ) : null}
        {facts?.appVersion && !hasOwnSection ? (
          <FactRow label="tsynapse" icon="version" value={facts.appVersion} />
        ) : null}
        <FactRow label={t`Last seen`} icon="lastSeen" value={lastSeen(device, now)} />
        {isStillOn ? (
          <FactRow
            label={t`Running for`}
            icon="since"
            value={spanUntil(new Date(now).toISOString(), Date.parse(phoneState.startedAt))}
          />
        ) : null}
        {inUseSince ? (
          <FactRow label={t`In use since`} icon="inUse" value={sinceTime(inUseSince, now)} />
        ) : null}
      </FactSection>
      <NetworkSection device={device} now={now} />
      <ReadinessSection device={device} now={now} />
      <SenderSection device={device} now={now} />
      <TailnetSection device={device} now={now} />
      <Fold head={t`Raw data`}>
        <RawDevice device={device} />
      </Fold>
    </YStack>
  );
}
