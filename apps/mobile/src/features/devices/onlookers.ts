import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

import { sinceTime } from '@/time/format-time';

export type Onlooker = NonNullable<Device['controlledBy']>[number];

export function controlledBy(
  { deviceId, name = t`an unknown device`, onlyWatches, since }: Onlooker,
  shownId: string,
  now: number,
): string {
  if (deviceId === shownId) {
    return since
      ? t`Controlled through a tunnel since ${{ time: sinceTime(since, now) }}`
      : t`Controlled through a tunnel`;
  }
  if (onlyWatches === true) {
    return since
      ? t`Watched by ${{ name }} since ${{ time: sinceTime(since, now) }}`
      : t`Watched by ${{ name }}`;
  }
  return since
    ? t`Controlled by ${{ name }} since ${{ time: sinceTime(since, now) }}`
    : t`Controlled by ${{ name }}`;
}

export function onlookersOf({ id, controlledBy: onlookers = [] }: Device, now: number): string[] {
  return onlookers.map((onlooker) => controlledBy(onlooker, id, now));
}
