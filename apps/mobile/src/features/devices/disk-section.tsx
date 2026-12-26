import type { Device } from '@tsynapse/api';
import { Fragment } from 'react';
import { Text } from 'tamagui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { timeAgo } from '@/time/format-time';

import { fullSoon, isOld, nameOfDisk, roomOn } from './disk-facts';
import { FactRow, FactSection } from './fact-section';

type DiskSectionProps = { readonly device: Device; readonly now: number };

export function DiskSection({ device, now }: DiskSectionProps) {
  const node = useNodes().data?.find(({ id }) => id === device.id);
  const { disks = [], disksAt } = node ?? {};
  if (!node || disks.length === 0) return null;
  const below = disks.find(({ holdsLinux }) => holdsLinux);
  return (
    <FactSection title="Free room">
      {disks.map((disk) => {
        const soon = fullSoon(disk);
        return (
          <Fragment key={disk.name ?? ''}>
            <FactRow label={nameOfDisk(disk, disks.length === 1)} value={roomOn(disk)} />
            {soon ? <FactRow label="Full at this pace" value={soon} /> : null}
          </Fragment>
        );
      })}
      {disksAt && isOld(node, now) ? (
        <FactRow label="Measured" value={timeAgo(disksAt, now)} />
      ) : null}
      {below ? (
        <Text fontSize="$2" color="$textMuted">
          {`The disk file of this Linux is on ${below.name}. When that drive is full, every program in Linux stops.`}
        </Text>
      ) : null}
    </FactSection>
  );
}
