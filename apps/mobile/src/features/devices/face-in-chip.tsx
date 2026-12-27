import type { Device } from '@tsynapse/api';
import { scale } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { DeviceFace } from './device-face';

const side = scale.size[5];
const nameComesFirst = { shrink: 1000, minW: 0, flexWrap: 'wrap', overflow: 'hidden' } as const;

type FaceInChipProps = { readonly device: Pick<Device, 'config' | 'os' | 'facts'> | undefined };

export function FaceInChip({ device }: FaceInChipProps) {
  return (
    <XStack aria-hidden {...nameComesFirst} width={side} height={side}>
      <View width={0} height={side} />
      <DeviceFace device={device} size={side} />
    </XStack>
  );
}

export const chipOf = (device: Device) => ({
  value: device.id,
  label: device.displayName || device.id,
  icon: <FaceInChip device={device} />,
});
