import type { Device } from '@tsynapse/api';
import { faded, Text } from '@tsynapse/ui';
import { Platform } from 'react-native';
import { View } from 'tamagui';

import { DeviceFace } from '@/features/devices/device-face';
import { openDevice } from '@/features/devices/open-device';

import { besideGap } from './room-beside';

const reachable = Platform.OS === 'web' ? {} : { accessible: true };
const beyondTheName = { top: 12, bottom: 4, left: 8, right: 16 } as const;

type SenderNameProps = { readonly name: string; readonly device: Device | undefined };

export function SenderName({ name, device }: SenderNameProps) {
  const opens = device
    ? {
        ...reachable,
        role: 'link',
        'aria-label': `${name}, show the device`,
        hitSlop: beyondTheName,
        cursor: 'pointer',
        onPress: () => openDevice(device),
        hoverStyle: { opacity: faded.hovered },
        pressStyle: { opacity: faded.pressed },
      }
    : {};
  return (
    <View maxW="100%" px="$2" py="$0.5" {...opens}>
      <Text fontSize="$2" fontWeight="600" color="$textMuted" numberOfLines={1}>
        {name}
      </Text>
    </View>
  );
}

type SenderFaceProps = {
  readonly device: Device | undefined;
  readonly size: number;
  readonly shown: boolean;
};

export function SenderFace({ device, size, shown }: SenderFaceProps) {
  if (!shown) return <View shrink={0} width={size + besideGap} />;
  const opens = device
    ? {
        cursor: 'pointer',
        onPress: () => openDevice(device),
        pressStyle: { opacity: faded.pressed },
      }
    : {};
  return (
    <View
      aria-hidden
      shrink={0}
      self="flex-end"
      justify="flex-end"
      minH="$true"
      ml="$-3"
      pl="$3"
      pr={besideGap}
      {...(opens as object)}
    >
      <DeviceFace device={device} size={size} />
    </View>
  );
}
