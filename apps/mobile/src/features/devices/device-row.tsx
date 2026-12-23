import type { Device } from '@tsynapse/api';
import { Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { View, XStack } from 'tamagui';

import { timeAgo } from '@/time/format-time';

import { BatteryMark } from './battery-mark';
import { showControls, UsualAction } from './device-actions';
import { mainAddress, ownerOf, summaryOf, systemOf } from './device-facts';
import { DeviceMark } from './device-mark';

type DeviceRowProps = {
  readonly device: Device;
  readonly usualOwner: string | undefined;
  readonly now: number;
};

function factsOf({ device, usualOwner, now }: DeviceRowProps): string {
  const { online, facts: said, lastSeenAt, config } = device;
  const seen = lastSeenAt ? `Seen ${timeAgo(lastSeenAt, now)}` : 'Never seen';
  const about = said?.model
    ? [said.model, systemOf(device)]
    : [systemOf(device), mainAddress(device)];
  const facts = online ? about : [seen];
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
          leading={<DeviceMark device={device} />}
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
