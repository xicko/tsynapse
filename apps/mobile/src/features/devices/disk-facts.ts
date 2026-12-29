import { plural, t } from '@lingui/core/macro';
import type { Node, NodeDisk } from '@tsynapse/api';

import { formatBytes } from '@/features/files/file-facts';

const hour = 3_600_000;
const soon = 24;
const oldAfter = 2 * hour;

export function nameOfDisk({ name, holdsLinux }: NodeDisk, isAlone: boolean): string {
  if (name && holdsLinux) return t`${name} of Windows`;
  return name ?? (isAlone ? t`Free` : t`This Linux`);
}

export function roomOn({ freeBytes, totalBytes }: NodeDisk): string {
  const [free, all] = [formatBytes(freeBytes), formatBytes(totalBytes)];
  return t`${free} of ${all}`;
}

export function fullSoon({ fullInSeconds }: NodeDisk): string | undefined {
  if (fullInSeconds === undefined) return undefined;
  const exact = (fullInSeconds * 1_000) / hour;
  if (Math.round(exact) > soon) return undefined;
  const step = exact < 10 ? 1 : 5;
  const hours = Math.round(exact / step) * step;
  if (hours < 1) return t`In less than an hour`;
  return plural(hours, {
    1: 'In about an hour',
    one: 'In about # hour',
    other: 'In about # hours',
  });
}

export function isOld({ disksAt }: Pick<Node, 'disksAt'>, now: number): boolean {
  return disksAt !== undefined && now - Date.parse(disksAt) > oldAfter;
}
