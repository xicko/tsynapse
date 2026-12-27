import type { Device } from '@tsynapse/api';
import { FolderGit2 } from '@tamagui/lucide-icons';
import { Group, Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { Fragment } from 'react';
import { Text, YStack } from 'tamagui';

import { useNodes } from '@/features/nodes/nodes-queries';
import { timeAgo } from '@/time/format-time';

import { fullSoon, isOld, nameOfDisk, roomOn } from './disk-facts';
import { FactRow, FactSection } from './fact-section';
import { leftByAgents } from './left-by-agents/left-by-agents-words';

type DiskSectionProps = { readonly device: Device; readonly now: number };

export function DiskSection({ device, now }: DiskSectionProps) {
  const node = useNodes().data?.find(({ id }) => id === device.id);
  const { disks = [], disksAt } = node ?? {};
  if (!node || disks.length === 0) return null;
  const below = disks.find(({ holdsLinux }) => holdsLinux);
  return (
    <YStack gap="$2">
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
      {node.capabilities.includes('agent') ? (
        <Group>
          <Row
            title={leftByAgents}
            icon={FolderGit2}
            onPress={() =>
              router.push({
                pathname: '/devices/left/[deviceId]',
                params: { deviceId: device.id },
              })
            }
          />
        </Group>
      ) : null}
    </YStack>
  );
}
