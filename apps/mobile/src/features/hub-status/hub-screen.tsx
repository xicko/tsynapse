import { t } from '@lingui/core/macro';
import type { HubStatus } from '@tsynapse/api';
import { Card, EmptyState, Section, Text } from '@tsynapse/ui';
import { ScrollView, YStack } from 'tamagui';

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
import { deviceLines, installedText, storeOf, wayText } from './status-facts';

function diskText(disk: HubStatus['disk']): string {
  if (!disk) return t`Not known`;
  const free = formatBytes(disk.freeBytes);
  const total = formatBytes(disk.totalBytes);
  return t`${free} free of ${total}`;
}

const pushOver = (name: string) => t`Push over ${name}`;

function DevicesTold({ devices, now }: Pick<HubStatus, 'devices'> & { readonly now: number }) {
  if (devices.length === 0) return null;
  return (
    <Section label={t`What devices sent`}>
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
        <FactSection title={t`This hub`}>
          <FactRow label={t`Version`} icon="version" value={version} />
          <FactRow label={t`Running since`} icon="since" value={fullTime(startedAt, now)} />
          <FactRow label={t`Disk`} icon="disk" value={diskText(disk)} />
          <FactRow
            label={t`Last backup`}
            icon="backup"
            value={lastBackupAt ? fullTime(lastBackupAt, now) : t`None yet`}
          />
          {push.map((way) => (
            <FactRow key={way.name} label={pushOver(way.name)} icon="push" value={wayText(way)} />
          ))}
        </FactSection>
        {storage ? (
          <FactSection title={t`What takes the room`}>
            {storage.map((stored) => (
              <FactRow
                key={stored.kind}
                {...storeOf(stored)}
                value={formatBytes(stored.sizeBytes)}
              />
            ))}
          </FactSection>
        ) : null}
        <FactSection title={t`Database`}>
          <FactRow label={t`Size`} icon="size" value={formatBytes(database.sizeBytes)} />
          {database.largestTables.map(({ name, sizeBytes }) => (
            <FactRow key={name} label={name} icon="table" value={formatBytes(sizeBytes)} />
          ))}
        </FactSection>
        {computers.length > 0 ? (
          <FactSection title={t`Computers`}>
            {computers.map((computer) => (
              <FactRow
                key={computer.deviceId}
                label={computer.name}
                icon="computer"
                value={installedText(computer)}
              />
            ))}
          </FactSection>
        ) : null}
        <DevicesTold devices={devices} now={now} />
        <YStack gap="$2">
          <CopyButton label={t`Copy as text`} text={status.text} />
          <Text px="$1" fontSize="$2" color="$textMuted">
            {t`With the names of your devices, without addresses, messages or notifications.`}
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
        title={t`This hub is older than the app`}
        message={t`Update the hub to see how it is doing.`}
      />
    );
  }
  return (
    <QueryView
      query={query}
      loading={t`Asking the hub…`}
      shape={<HubShape />}
      failed={t`Could not read how the hub is doing`}
    >
      {(status) => <Report status={status} />}
    </QueryView>
  );
}
