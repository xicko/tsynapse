import { Reveal } from '@tsynapse/ui';
import { useMemo } from 'react';
import { YStack } from 'tamagui';

import { useDevices } from '@/features/devices/devices-queries';

import { ComputerCard } from '../../computers/computer-card';
import { deviceNamed } from '../../computers/named-device';
import { parseInline } from '../markdown/inline';

import { devicesIn, runGroups } from './runs';

const mostCards = 3;

type NamedComputersProps = { readonly children: string; readonly shown: boolean };

export function NamedComputers({ children, shown }: NamedComputersProps) {
  const { data: devices = [] } = useDevices();
  const names = useMemo(
    () => (shown ? devicesIn(runGroups(parseInline(children))) : []),
    [children, shown],
  );
  const named = [...new Set(names.flatMap((name) => deviceNamed(name, devices) ?? []))];
  return (
    <Reveal open={named.length > 0} inGap="$2">
      <YStack gap="$2" pt="$2">
        {named.slice(0, mostCards).map((device) => (
          <ComputerCard key={device.id} device={device} />
        ))}
      </YStack>
    </Reveal>
  );
}
