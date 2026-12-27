import type { Device } from '@tsynapse/api';
import { Row, StatusDot, type MenuItem } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View, XStack } from 'tamagui';

import { takesDropsFor } from '@/features/files/drop-anywhere/takes-drops';
import { timeAgo } from '@/time/format-time';

import { BatteryMark } from './battery-mark';
import { useWorkingAgents } from './characters/use-working-agents';
import { UsualAction } from './device-actions';
import { hasBattery, inUseNow, mainAddress, ownerOf, summaryOf, systemOf } from './device-facts';
import { keyWarning } from './device-key';
import { DeviceMark } from './device-mark';
import { powerStateOf } from './power/power-view';
import { openDevice } from './open-device';
import { useDeviceMenu } from './use-device-menu';
import { wakeResultOf } from './wake-result';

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
  const { online, facts: said, lastSeenAt, config, inUseSince } = device;
  const seen = lastSeenAt ? `Seen ${timeAgo(lastSeenAt, now)}` : 'Never seen';
  const isWaking = wakeResultOf(device)?.open === true;
  const about = said?.model
    ? [said.model, systemOf(device)]
    : [systemOf(device), mainAddress(device)];
  const doing = [inUseSince && inUseNow, ...(agents > 0 ? [workOf(agents)] : about)];
  const powerState = powerStateOf(device);
  const facts = powerState ? [powerState] : online ? doing : [isWaking ? 'Waking…' : seen];
  const hasOtherOwner = usualOwner !== undefined && ownerOf(device) !== usualOwner;
  if (device.belongsToOther || hasOtherOwner) facts.push(ownerOf(device));
  if (!config.batterySyncEnabled && hasBattery(device)) facts.push('Battery sync off');
  return facts.filter(Boolean).join(' · ');
}

type DeviceLineProps = DeviceRowProps & {
  readonly actions?: readonly MenuItem[];
  readonly beside?: ReactNode;
  readonly mark?: ReactNode;
};

export function DeviceLine({ actions = [], beside, mark, ...props }: DeviceLineProps) {
  const { device, now, shown } = props;
  const { displayName, battery } = device;
  const warning = keyWarning(device, now);
  const workingAgents = useWorkingAgents(device);
  const said = [summaryOf(device), workingAgents > 0 && workOf(workingAgents), warning];
  return (
    <XStack {...takesDropsFor(device.id)} items="center" bg={shown ? '$accentSurface' : '$surface'}>
      <View flex={1} minW={0}>
        <Row
          title={displayName}
          titleLines={1}
          shown={shown}
          problem={warning}
          detail={factsOf(props, workingAgents)}
          label={`${said.filter(Boolean).join('. ')}. Show details`}
          leading={mark ?? <DeviceMark device={device} />}
          trailing={
            <XStack items="center" gap="$2">
              {battery ? <BatteryMark battery={battery} now={now} /> : null}
              <StatusDot tone={device.online ? 'success' : 'neutral'} />
            </XStack>
          }
          actions={actions}
          onPress={() => openDevice(device)}
        />
      </View>
      {beside ? <View pr="$2">{beside}</View> : null}
    </XStack>
  );
}

export function DeviceRow(props: DeviceRowProps) {
  const { device } = props;
  const menu = useDeviceMenu(device);
  return (
    <DeviceLine {...props} actions={menu} beside={<UsualAction device={device} menu={menu} />} />
  );
}
