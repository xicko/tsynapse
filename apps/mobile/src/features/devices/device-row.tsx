import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Row, type MenuItem } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import { View, XStack } from 'tamagui';

import { takesDropsFor } from '@/features/files/drop-anywhere/takes-drops';
import { useHasMockLocation } from '@/features/mock-location/mock-location-queries';

import { useWorkingAgents } from './characters/use-working-agents';
import { UsualAction } from './device-actions';
import { summaryOf } from './device-facts';
import { keyWarning } from './device-key';
import { DeviceLines, workOf } from './device-lines';
import { DeviceMark } from './device-mark';
import { onlookersOf } from './onlookers';
import { openDevice } from './open-device';
import { useDeviceMenu } from './use-device-menu';

type DeviceRowProps = {
  readonly device: Device;
  readonly usualOwner: string | undefined;
  readonly now: number;
  readonly shown?: boolean | undefined;
};

type DeviceLineProps = DeviceRowProps & {
  readonly actions?: readonly MenuItem[];
  readonly beside?: ReactNode;
  readonly mark?: ReactNode;
};

export function DeviceLine({
  device,
  usualOwner,
  now,
  shown,
  actions = [],
  beside,
  mark,
}: DeviceLineProps) {
  const warning = keyWarning(device, now);
  const workingAgents = useWorkingAgents(device);
  const hasMockLocation = useHasMockLocation()(device.id);
  const said = [
    summaryOf(device),
    ...onlookersOf(device, now),
    hasMockLocation && t`Mock location is on`,
    workingAgents > 0 && workOf(workingAgents),
    warning,
  ];
  return (
    <XStack {...takesDropsFor(device.id)} items="center" bg={shown ? '$accentSurface' : '$surface'}>
      <View flex={1} minW={0}>
        <Row
          title={device.displayName}
          titleLines={2}
          shown={shown}
          problem={warning}
          label={t`${{ join: said.filter(Boolean).join('. ') }}. Show details`}
          leading={mark ?? <DeviceMark device={device} />}
          trailing={null}
          actions={actions}
          onPress={() => openDevice(device)}
        >
          <DeviceLines
            device={device}
            usualOwner={usualOwner}
            now={now}
            agents={workingAgents}
            hasMockLocation={hasMockLocation}
          />
        </Row>
      </View>
      {beside ? (
        <View ml="$-4" pr="$2">
          {beside}
        </View>
      ) : null}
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
