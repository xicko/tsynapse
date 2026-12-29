import { t } from '@lingui/core/macro';
import type { Device, NodeDisk } from '@tsynapse/api';
import { Group, Row, Text } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Fragment } from 'react';
import { YStack } from 'tamagui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { timeAgo } from '@/time/format-time';

import { fullSoon, isOld, nameOfDisk, roomOn } from './disk-facts';
import { GrownFolder } from './grown-folder';
import { FactFold, FactRow, FactSection } from './fact-section';
import { DiskChart } from './history/disk-chart';
import { useIsOwn } from './history/use-is-own';
import { leftByAgents } from './left-by-agents/left-by-agents-words';

type DiskRowProps = {
  readonly device: Device;
  readonly disk: NodeDisk;
  readonly name: string;
};

function DiskRow({ device, disk, name }: DiskRowProps) {
  const row = <FactRow label={name} icon="disk" value={roomOn(disk)} />;
  if (!useIsOwn(device)) return row;
  return (
    <FactFold name={`${name}, ${roomOn(disk)}`} head={row}>
      <DiskChart deviceId={device.id} disk={disk.name} label={name} />
    </FactFold>
  );
}

type DiskSectionProps = { readonly device: Device; readonly now: number };

export function DiskSection({ device, now }: DiskSectionProps) {
  const node = useNodes().data?.find(({ id }) => id === device.id);
  const { disks = [], disksAt } = node ?? {};
  if (!node || disks.length === 0) return null;
  const below = disks.find(({ holdsLinux }) => holdsLinux);
  return (
    <YStack gap="$2">
      <FactSection title={t`Free space`}>
        {disks.map((disk) => {
          const soon = fullSoon(disk);
          return (
            <Fragment key={disk.name ?? ''}>
              <DiskRow device={device} disk={disk} name={nameOfDisk(disk, disks.length === 1)} />
              {disk.hasGrown ? <GrownFolder device={device} now={now} /> : null}
              {soon ? <FactRow label={t`Full at this speed`} icon="fullSoon" value={soon} /> : null}
            </Fragment>
          );
        })}
        {disksAt && isOld(node, now) ? (
          <FactRow label={t`Measured`} icon="measured" value={timeAgo(disksAt, now)} />
        ) : null}
        {below ? (
          <Text fontSize="$2" color="$textMuted">
            {t`The disk file of this Linux is on ${{ name: below.name ?? '' }}. When that drive is full, every program in Linux stops.`}
          </Text>
        ) : null}
      </FactSection>
      {node.capabilities.includes('agent') ? (
        <Group>
          <Row
            title={leftByAgents}
            icon="worktrees"
            onPress={() =>
              router.push({ pathname: '/devices/left/[deviceId]', params: { deviceId: device.id } })
            }
          />
        </Group>
      ) : null}
    </YStack>
  );
}
