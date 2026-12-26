import type { Device } from '@tsynapse/api';
import { Row, StatusDot } from '@tsynapse/ui';
import { View, XStack } from 'tamagui';

import { takesDropsFor } from '@/features/files/drop-anywhere/takes-drops';
import { timeAgo } from '@/time/format-time';

import { BatteryMark } from './battery-mark';
import { useWorkingAgents } from './characters/use-working-agents';
import { UsualAction } from './device-actions';
import { mainAddress, ownerOf, summaryOf, systemOf } from './device-facts';
import { keyWarning } from './device-key';
import { DeviceMark } from './device-mark';
import { powerStateOf } from './power/power-view';
import { showControls } from './show-controls';
import { openDevice, useDeviceMenu } from './use-device-menu';

type DeviceRowProps = {
  readonly device: Device;
  readonly usualOwner: string | undefined;
  readonly now: number;
  readonly shown?: boolean | undefined;
};

function workOf(agents: number): string {
  return agents === 1 ? '1 agent is working' : `${agents} agents are working`;
}

function factsOf({ device, usualOwner, now }: DeviceRowProps, agents: number): string {
  const { online, facts: said, lastSeenAt, config } = device;
  const seen = lastSeenAt ? `Seen ${timeAgo(lastSeenAt, now)}` : 'Never seen';
  const about = said?.model
    ? [said.model, systemOf(device)]
    : [systemOf(device), mainAddress(device)];
  const doing = agents > 0 ? [workOf(agents)] : about;
  const powerState = powerStateOf(device);
  const facts = powerState ? [powerState] : online ? doing : [seen];
  const hasOtherOwner = usualOwner !== undefined && ownerOf(device) !== usualOwner;
  if (device.belongsToOther || hasOtherOwner) facts.push(ownerOf(device));
  const hasNoBattery = said?.kind === 'desktop' || said?.kind === 'server';
  if (!config.batterySyncEnabled && !hasNoBattery) facts.push('Battery sync off');
  return facts.filter(Boolean).join(' · ');
}

export function DeviceRow(props: DeviceRowProps) {
  const { device, now, shown } = props;
  const { displayName, battery } = device;
  const warning = keyWarning(device, now);
  const workingAgents = useWorkingAgents(device);
  return (
    <XStack {...takesDropsFor(device.id)} items="center" bg={shown ? '$accentSurface' : '$surface'}>
      <View flex={1} minW={0}>
        <Row
          title={displayName}
          titleLines={1}
          shown={shown}
          problem={warning}
          detail={factsOf(props, workingAgents)}
          label={`${[summaryOf(device), warning].filter(Boolean).join('. ')}. Show details`}
          leading={<DeviceMark device={device} />}
          trailing={
            <XStack items="center" gap="$2">
              {battery ? <BatteryMark battery={battery} now={now} /> : null}
              <StatusDot tone={device.online ? 'success' : 'neutral'} />
            </XStack>
          }
          actions={useDeviceMenu(device)}
          onPress={() => openDevice(device)}
          onLongPress={() => showControls(device)}
        />
      </View>
      <View pr="$2">
        <UsualAction device={device} />
      </View>
    </XStack>
  );
}
