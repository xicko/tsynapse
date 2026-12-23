import type { File as HubFile } from '@tsynapse/api';

import { fullTime, spanUntil, timeAgo, timeUntil } from '@/time/format-time';

const aDay = 24 * 60 * 60_000;

const sizeUnits = ['B', 'KB', 'MB', 'GB', 'TB'] as const;

function sizeText(bytes: number, precision: number): string {
  let unit = 0;
  let amount = Math.max(0, bytes);
  while (Math.round(amount * precision) / precision >= 1024 && unit < sizeUnits.length - 1) {
    amount /= 1024;
    unit += 1;
  }
  return `${Math.round(amount * precision) / precision} ${sizeUnits[unit] ?? 'B'}`;
}

export function formatBytes(bytes: number): string {
  return sizeText(bytes, 100);
}

export function formatSpeed(bytesPerSecond: number): string {
  return `${sizeText(bytesPerSecond, 10)}/s`;
}

export function expiryOf({ expiresAt }: Pick<HubFile, 'expiresAt'>, now: number) {
  return expiresAt && `Expires ${timeUntil(expiresAt, now)}`;
}

export function timeLeftOf({ expiresAt }: Pick<HubFile, 'expiresAt'>, now: number) {
  return expiresAt && `${spanUntil(expiresAt, now)} left`;
}

export function expiresSoon({ expiresAt }: Pick<HubFile, 'expiresAt'>, now: number): boolean {
  return expiresAt !== undefined && Date.parse(expiresAt) - now < aDay;
}

type Delivery = Pick<HubFile, 'recipientId' | 'deliveredAt' | 'deliveryProblem' | 'expiresAt'>;

export function deliveryOf(file: Delivery, recipientName: string | undefined) {
  if (!file.recipientId) return undefined;
  const target = `For ${recipientName ?? 'one device'}`;
  if (file.deliveredAt) return `${target}, delivered`;
  return file.deliveryProblem ? `${target}, not taken yet` : `${target}, waiting`;
}

export function deliveryDetails(file: Delivery, recipientName: string | undefined, now: number) {
  if (!file.recipientId) return undefined;
  const { deliveredAt, deliveryProblem, expiresAt } = file;
  const name = recipientName ?? 'The other device';
  if (deliveredAt) {
    return `${name} has it since ${fullTime(deliveredAt, now)} (${timeAgo(deliveredAt, now)})`;
  }
  const limit = expiresAt ? ', unless the file expires first' : '';
  if (deliveryProblem) {
    return `${name} could not take it: ${deliveryProblem}. The hub keeps it for ${name}${limit}.`;
  }
  return `${name} takes it as soon as it is connected${limit}.`;
}

export function percentOf(done: number, total: number): number {
  if (total <= 0) return 0;
  return Math.min(100, Math.floor((done / total) * 100));
}
