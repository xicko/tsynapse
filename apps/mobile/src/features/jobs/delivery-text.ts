import { plural, t } from '@lingui/core/macro';
import type { DeliveryTarget, JobRun } from '@tsynapse/api';

import { firstInAList } from '@/sentences/in-a-list';

const justStarted = 10_000;
const mostNamed = 3;

type NameOf = (deviceId: string) => string | undefined;

function named(targets: readonly DeliveryTarget[], nameOf: NameOf): string {
  const names = targets.map(({ deviceId }) => (deviceId ? (nameOf(deviceId) ?? '…') : 'ntfy'));
  return firstInAList(names, mostNamed);
}

function sentTo(targets: readonly DeliveryTarget[]): string {
  const devices = targets.filter(({ deviceId }) => deviceId).length;
  if (devices === 0) return t`Sent to ntfy`;
  return devices === targets.length
    ? plural(devices, { one: 'Sent to # device', other: 'Sent to # devices' })
    : plural(devices, { one: 'Sent to # device and ntfy', other: 'Sent to # devices and ntfy' });
}

export function deliveryText(
  { delivery, startedAt }: Pick<JobRun, 'delivery' | 'startedAt'>,
  nameOf: NameOf,
  now: number,
): string | undefined {
  if (!delivery) return undefined;
  const { targets } = delivery;
  if (targets.length === 0) return t`No phone is set up for messages`;
  const inState = (wanted: DeliveryTarget['state']) =>
    targets.filter(({ state }) => state === wanted);
  const [sent, waiting, dropped] = [inState('sent'), inState('waiting'), inState('dropped')];
  if (waiting.length > 0 && now - Date.parse(startedAt) < justStarted) return t`Sending…`;
  const [awaited, left] = [named(waiting, nameOf), named(dropped, nameOf)];
  return [
    sent.length > 0 && sentTo(sent),
    awaited && t`Waits for ${awaited}`,
    left && t`Not sent to ${left}`,
  ]
    .filter(Boolean)
    .join(' · ');
}
