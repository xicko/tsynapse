import type { Device } from '@tsynapse/api';
import { Laptop, Monitor, Server, Smartphone, Tablet } from '@tamagui/lucide-icons';
import { PlatformIcon } from '@tsynapse/ui';
import { Text, View } from 'tamagui';

import { kindOf, type DeviceKind } from './device-facts';

export const pictures: Readonly<Record<DeviceKind, typeof Monitor>> = {
  phone: Smartphone,
  tablet: Tablet,
  laptop: Laptop,
  desktop: Monitor,
  server: Server,
  unknown: Monitor,
};

const size = 40;
const systemSize = 14;

function HubMark() {
  return (
    <View
      aria-hidden
      position="absolute"
      t={-9}
      l={-6}
      px={5}
      rounded="$round"
      borderWidth={1}
      borderColor="$borderStrong"
      bg="$surface"
    >
      <Text fontSize={10} lineHeight={14} fontWeight="600" color="$textMuted">
        Hub
      </Text>
    </View>
  );
}

export function DeviceMark({ device }: { readonly device: Device }) {
  const Picture = pictures[kindOf(device)];
  return (
    <View
      width={size}
      height={size}
      items="center"
      justify="center"
      rounded="$4"
      bg="$control"
      opacity={device.online ? 1 : 0.7}
    >
      <Picture size={22} strokeWidth={1.7} color="$color" />
      <View
        position="absolute"
        r={-4}
        b={-4}
        width={systemSize + 6}
        height={systemSize + 6}
        items="center"
        justify="center"
        rounded="$round"
        bg="$surface"
      >
        <PlatformIcon platform={device.os} size={systemSize} />
      </View>
      {device.hostsHub ? <HubMark /> : null}
    </View>
  );
}
