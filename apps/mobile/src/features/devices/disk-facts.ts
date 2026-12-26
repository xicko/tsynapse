import type { Node, NodeDisk } from '@tsynapse/api';

import { formatBytes } from '@/features/files/file-facts';

const hour = 3_600_000;
const soon = 24;
const oldAfter = 2 * hour;

export function nameOfDisk({ name, holdsLinux }: NodeDisk, isAlone: boolean): string {
  if (holdsLinux) return `${name} of Windows`;
  return name ?? (isAlone ? 'Free' : 'This Linux');
}

export const roomOn = ({ freeBytes, totalBytes }: NodeDisk): string =>
  `${formatBytes(freeBytes)} of ${formatBytes(totalBytes)}`;

export function fullSoon({ fullInSeconds }: NodeDisk): string | undefined {
  if (fullInSeconds === undefined) return undefined;
  const hours = Math.round((fullInSeconds * 1_000) / hour);
  if (hours > soon) return undefined;
  if (hours < 1) return 'In less than an hour';
  return hours === 1 ? 'In about an hour' : `In about ${hours} hours`;
}

export function isOld({ disksAt }: Pick<Node, 'disksAt'>, now: number): boolean {
  return disksAt !== undefined && now - Date.parse(disksAt) > oldAfter;
}
