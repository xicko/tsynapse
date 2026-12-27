import type { HubStatus } from '@tsynapse/api';
import { Card, EmptyState, Section } from '@tsynapse/ui';
import { ScrollView, Text, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { ExitNodeNote } from '@/events/exit-node-note';
import { OtherAddressNote } from '@/events/other-address-note';
import { CopyButton } from '@/features/devices/copy-button';
import { FactRow, FactSection } from '@/features/devices/fact-section';
import { formatBytes } from '@/features/files/file-facts';
import { ProblemMessages } from '@/features/problems/problem-messages';
import { isMissing } from '@/hub/is-missing';
import { QueryView } from '@/queries/query-view';
import { fullTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { HubShape } from './hub-shape';
import { useHubStatus } from './hub-status-queries';
import { deviceLines, storedText, wayText } from './status-facts';

function DevicesTold({ devices, now }: Pick<HubStatus, 'devices'> & { readonly now: number }) {
  if (devices.length === 0) return null;
  return (
    <Section label="What devices sent">
      <Card gap="$3">
        {devices.map((device) => (
          <YStack key={device.deviceId} gap="$0.5">
            <Text fontSize="$3" fontWeight="600">
              {[device.name, device.appVersion].filter(Boolean).join(' · ')}
            </Text>
            {deviceLines(device, now).map((line) => (
              <Text key={line} fontSize="$2" color="$textMuted">
                {line}
              </Text>
            ))}
          </YStack>
        ))}
      </Card>
    </Section>
  );
}

function Report({ status }: { readonly status: HubStatus }) {
  const now = useNow();
  const { version, startedAt, disk, storage, database, lastBackupAt, push } = status;
  const { computers, devices } = status;
  return (
    <ScrollView bg="$background">
      <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
        <ExitNodeNote inGap="$5" px="$1" fontSize="$3" />
        <OtherAddressNote inGap="$5" px="$1" fontSize="$3" />
        <FactSection title="This hub">
          <FactRow label="Version" value={version} />
          <FactRow label="Running since" value={fullTime(startedAt, now)} />
          <FactRow
            label="Disk"
            value={
              disk
                ? `${formatBytes(disk.freeBytes)} free of ${formatBytes(disk.totalBytes)}`
                : 'Not known'
            }
          />
          <FactRow
            label="Last backup"
            value={lastBackupAt ? fullTime(lastBackupAt, now) : 'None yet'}
          />
          {push.map((way) => (
            <FactRow key={way.name} label={`Push over ${way.name}`} value={wayText(way)} />
          ))}
        </FactSection>
        {storage ? (
          <FactSection title="What takes the room">
            {storage.map((stored) => (
              <FactRow
                key={stored.kind}
                label={storedText(stored)}
                value={formatBytes(stored.sizeBytes)}
              />
            ))}
          </FactSection>
        ) : null}
        <FactSection title="Database">
          <FactRow label="Size" value={formatBytes(database.sizeBytes)} />
          {database.largestTables.map(({ name, sizeBytes }) => (
            <FactRow key={name} label={name} value={formatBytes(sizeBytes)} />
          ))}
        </FactSection>
        {computers.length > 0 ? (
          <FactSection title="Computers">
            {computers.map(({ deviceId, name, version: installed, linked }) => (
              <FactRow
                key={deviceId}
                label={name}
                value={`${installed} · ${linked ? 'linked' : 'not linked'}`}
              />
            ))}
          </FactSection>
        ) : null}
        <DevicesTold devices={devices} now={now} />
        <YStack gap="$2">
          <CopyButton label="Copy as Text" text={status.text} />
          <Text px="$1" fontSize="$2" color="$textMuted">
            With the names of your devices, without addresses, notes or notifications.
          </Text>
        </YStack>
        <ProblemMessages />
      </PageColumn>
    </ScrollView>
  );
}

export function HubScreen() {
  const query = useHubStatus();
  if (isMissing(query.error)) {
    return (
      <EmptyState
        title="This hub is older than the app"
        message="Update the hub to see how it is doing."
      />
    );
  }
  return (
    <QueryView
      query={query}
      loading="Asking the hub…"
      shape={<HubShape />}
      failed="Could not read how the hub is doing"
    >
      {(status) => <Report status={status} />}
    </QueryView>
  );
}
