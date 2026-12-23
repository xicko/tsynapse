import type { Device } from '@tsynapse/api';
import { PlatformIcon, Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { View, XStack } from 'tamagui';

import { timeAgo } from '@/time/format-time';

import { BatteryMark } from './battery-mark';
import { showControls, UsualAction } from './device-actions';
import { mainAddress, ownerOf, summaryOf } from './device-facts';

const iconSize = 28;

type PlatformMarkProps = Pick<Device, 'os' | 'online'>;

function PlatformMark({ os, online }: PlatformMarkProps) {
  return (
    <View width={iconSize} height={iconSize} opacity={online ? 1 : 0.7}>
      <PlatformIcon platform={os} size={iconSize} />
      <View
        position="absolute"
        r={-4}
        b={-4}
        width={12}
        height={12}
        rounded="$round"
        borderWidth={2}
        borderColor={online ? '$surface' : '$borderStrong'}
        bg={online ? '$success' : '$surface'}
      />
    </View>
  );
}

type DeviceRowProps = {
  readonly device: Device;
  readonly usualOwner: string | undefined;
  readonly now: number;
};

function factsOf({ device, usualOwner, now }: DeviceRowProps): string {
  const { online, os, lastSeenAt, config } = device;
  const seen = lastSeenAt ? `Seen ${timeAgo(lastSeenAt, now)}` : 'Never seen';
  const facts = online ? [os, mainAddress(device)] : [seen];
  if (usualOwner !== undefined && ownerOf(device) !== usualOwner) facts.push(ownerOf(device));
  if (!config.batterySyncEnabled) facts.push('Battery sync off');
  return facts.filter(Boolean).join(' · ');
}

export function DeviceRow(props: DeviceRowProps) {
  const { device, now } = props;
  const { id, displayName, battery } = device;
  return (
    <XStack items="center">
      <View flex={1} minW={0}>
        <Row
          title={displayName}
          titleLines={1}
          detail={factsOf(props)}
          label={`${summaryOf(device)}. Show details`}
          leading={<PlatformMark {...device} />}
          trailing={battery ? <BatteryMark battery={battery} now={now} /> : null}
          onPress={() => router.push({ pathname: '/devices/[deviceId]', params: { deviceId: id } })}
          onLongPress={() => showControls(device)}
        />
      </View>
      <View pr="$2">
        <UsualAction device={device} />
      </View>
    </XStack>
  );
}
