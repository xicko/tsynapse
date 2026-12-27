import { t } from '@lingui/core/macro';
import type { File as HubFile } from '@tsynapse/api';

import { fullTime, spanUntil, timeAgo, timeUntil } from '@/time/format-time';

const aDay = 24 * 60 * 60_000;

const sizeUnits = ['B', 'KB', 'MB', 'GB', 'TB'] as const;

const threeDigits = (amount: number) =>
  amount >= 100 ? Math.round(amount) : Number(amount.toPrecision(3));

export function formatBytes(bytes: number): string {
  let unit = 0;
  let amount = Math.max(0, bytes);
  while (threeDigits(amount) >= 1000 && unit < sizeUnits.length - 1) {
    amount /= 1000;
    unit += 1;
  }
  return `${threeDigits(amount)} ${sizeUnits[unit] ?? 'B'}`;
}

export const formatSpeed = (bytesPerSecond: number) => `${formatBytes(bytesPerSecond)}/s`;

export function expiryOf({ expiresAt }: Pick<HubFile, 'expiresAt'>, now: number) {
  const time = expiresAt && timeUntil(expiresAt, now);
  return time && t`Expires ${time}`;
}

export function timeLeftOf({ expiresAt }: Pick<HubFile, 'expiresAt'>, now: number) {
  const span = expiresAt && spanUntil(expiresAt, now);
  return span && t`${span} left`;
}

export function expiresSoon({ expiresAt }: Pick<HubFile, 'expiresAt'>, now: number): boolean {
  return expiresAt !== undefined && Date.parse(expiresAt) - now < aDay;
}

export const forWhom = (recipientName: string | undefined) =>
  recipientName ? t`For ${recipientName}` : t`For one device`;

type Delivery = Pick<HubFile, 'recipientId' | 'deliveredAt' | 'deliveryProblem' | 'expiresAt'>;

export function deliveryOf(file: Delivery, recipientName: string | undefined) {
  if (!file.recipientId) return undefined;
  const state = file.deliveryProblem ? t`not taken yet` : t`waiting`;
  return [forWhom(recipientName), file.deliveredAt ? t`delivered` : state].join(', ');
}

export function deliveryDetails(file: Delivery, recipientName: string | undefined, now: number) {
  if (!file.recipientId) return undefined;
  const { deliveredAt, deliveryProblem, expiresAt } = file;
  const name = recipientName ?? t`The other device`;
  if (deliveredAt) {
    const [time, passed] = [fullTime(deliveredAt, now), timeAgo(deliveredAt, now)];
    return t`${name} has it since ${time} (${passed})`;
  }
  if (deliveryProblem) {
    const problem = t`${name} could not take it: ${deliveryProblem}.`;
    const kept = expiresAt
      ? t`The hub keeps it for that device until the file expires.`
      : t`The hub keeps it for that device.`;
    return [problem, kept].join(' ');
  }
  return expiresAt
    ? t`${name} takes it as soon as it is connected, unless the file expires first.`
    : t`${name} takes it as soon as it is connected.`;
}

export function percentOf(done: number, total: number): number {
  if (total <= 0) return 0;
  return Math.min(100, Math.floor((done / total) * 100));
}
