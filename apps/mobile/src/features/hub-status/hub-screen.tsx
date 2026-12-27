import { t } from '@lingui/core/macro';
import type { HubStatus } from '@tsynapse/api';
import { Card, Group, Row, Section, Text } from '@tsynapse/ui';
import { ScrollView, YStack } from 'tamagui';

import { CopyButton } from '@/components/copy-button';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { ExitNodeNote } from '@/events/exit-node-note';
import { OtherAddressNote } from '@/events/other-address-note';
import { FactRow, FactSection } from '@/features/devices/fact-section';
import { formatBytes } from '@/features/files/file-facts';
import { NeedsAttention } from '@/features/problems/needs-attention';
import { BackupsRow } from '@/features/settings/backups/backups-row';
import { useHub } from '@/hub/hub-session';
import { ArrivesTogether } from '@/queries/arrives-together';
import { QueryView } from '@/queries/query-view';
import { openSheet } from '@/sheets/open-sheet';
import { fullTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { AppTrialSection } from './app-trial';
import { HubShape } from './hub-shape';
import { useHubStatus } from './hub-status-queries';
import { deviceLines, installedText, storeOf, wayText } from './status-facts';
import { WakeSwitch } from './wake-switch';

function diskText(disk: HubStatus['disk']): string {
  if (!disk) return t`Not known`;
  const free = formatBytes(disk.freeBytes);
  const total = formatBytes(disk.totalBytes);
  return t`${free} free of ${total}`;
}

const pushOver = (name: string) => t`Push messages through ${name}`;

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
  const { version, startedAt, disk, storage, push, computers, devices } = status;
  return (
    <YStack gap="$5">
      <FactSection title={t`This hub`}>
        <FactRow label={t`Version`} icon="version" value={version} />
        <FactRow label={t`Running since`} icon="since" value={fullTime(startedAt, now)} />
        <FactRow label={t`Disk`} icon="disk" value={diskText(disk)} />
        {push.map((way) => (
          <FactRow key={way.name} label={pushOver(way.name)} icon="push" value={wayText(way)} />
        ))}
      </FactSection>
      <AppTrialSection now={now} />
      {storage ? (
        <FactSection title={t`What uses the space`}>
          {storage.map((stored) => (
            <FactRow key={stored.kind} {...storeOf(stored)} value={formatBytes(stored.sizeBytes)} />
          ))}
        </FactSection>
      ) : null}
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
    </YStack>
  );
}

const older = {
  title: t`This hub is older than the app`,
  message: t`Update the hub to see how it is doing.`,
};

export function HubScreen() {
  const { hubUrl } = useHub();
  return (
    <ArrivesTogether loading={t`Asking the hub…`}>
      <ScrollView bg="$background">
        <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
          <ExitNodeNote inGap="$5" px="$1" fontSize="$3" />
          <OtherAddressNote inGap="$5" px="$1" fontSize="$3" />
          <NeedsAttention onlyIf="in time" />
          <Group>
            <Row
              title={t`Address`}
              icon="address"
              detail={hubUrl}
              onPress={() => void openSheet('hub-address-sheet')}
            />
            <Row
              title={t`Connect another device`}
              icon="qrCode"
              onPress={() => void openSheet('add-device-sheet')}
            />
            <BackupsRow />
            <WakeSwitch />
          </Group>
          <NeedsAttention onlyIf="late" />
          <QueryView
            query={useHubStatus()}
            loading={t`Asking the hub…`}
            shape={<HubShape />}
            failed={t`Could not read how the hub is doing`}
            gone={older}
            fits="content"
          >
            {(status) => <Report status={status} />}
          </QueryView>
        </PageColumn>
      </ScrollView>
    </ArrivesTogether>
  );
}
