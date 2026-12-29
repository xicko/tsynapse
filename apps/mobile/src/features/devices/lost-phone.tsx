import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Group, Section } from '@tsynapse/ui';

import { AccessRow } from './access-row';
import { isAndroid, isComputer } from './device-facts';
import { useIsOwn } from './history/use-is-own';
import { LockAppRow } from './lock-app-row';
import { RingRows } from './ring-rows';

export function LostPhone({ device, now }: { readonly device: Device; readonly now: number }) {
  const isOwn = useIsOwn(device);
  const isPhone = device.os !== '' && !isComputer(device);
  if (device.current || !isPhone || !(isOwn || isAndroid(device))) return null;
  return (
    <Section label={t`Lost phone`}>
      <Group>
        {isAndroid(device) ? <RingRows device={device} /> : null}
        {isOwn && isAndroid(device) ? <LockAppRow device={device} now={now} /> : null}
        {isOwn ? <AccessRow device={device} now={now} /> : null}
      </Group>
    </Section>
  );
}
