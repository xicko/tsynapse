import { plural, t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Group, Row, Section } from '@tsynapse/ui';

import { batteryState } from '@/features/devices/battery-facts';
import { mayWake, WakeAction } from '@/features/devices/device-actions';
import { deviceGroups, ownDevices } from '@/features/devices/device-groups';
import { KindIcon } from '@/features/devices/device-mark';
import { DeviceLine } from '@/features/devices/device-row';

import { QuietLine } from './quiet-line';

function isWorthALine(device: Device, now: number): boolean {
  const { online, battery } = device;
  const isBatteryKnown = battery !== undefined && batteryState(battery, now) !== 'old';
  return online || isBatteryKnown || mayWake(device);
}

type DevicesPartProps = {
  readonly devices: readonly Device[];
  readonly now: number;
  readonly showAll: () => void;
};

export function DevicesPart({ devices, now, showAll }: DevicesPartProps) {
  const others = deviceGroups(ownDevices(devices))
    .flatMap(({ items }) => items)
    .filter(({ current }) => !current);
  const shown = others.filter((device) => isWorthALine(device, now));
  const left = others.length - shown.length;
  return (
    <Section label={t`Devices`}>
      {others.length > 0 ? (
        <Group>
          {shown.map((device) => (
            <DeviceLine
              key={device.id}
              device={device}
              usualOwner={undefined}
              now={now}
              mark={<KindIcon device={device} />}
              beside={mayWake(device) ? <WakeAction device={device} /> : undefined}
            />
          ))}
          {left > 0 ? (
            <Row
              title={plural(left, { one: '# more is off', other: '# more are off' })}
              icon="more"
              onPress={showAll}
            />
          ) : null}
        </Group>
      ) : (
        <QuietLine>{t`No other device is in your tailnet.`}</QuietLine>
      )}
    </Section>
  );
}
