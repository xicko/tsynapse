import { isRecord } from '@/storage/is-record';
import { storage, storageKeys } from '@/storage/storage';

const anHour = 60 * 60_000;
const aDay = 24 * anHour;

function read(key: string): Readonly<Record<string, unknown>> {
  try {
    const kept: unknown = JSON.parse(storage.getString(key) ?? '');
    return isRecord(kept) ? kept : {};
  } catch {
    return {};
  }
}

const isLately = (at: unknown, now: number): at is number =>
  typeof at === 'number' && at <= now && now - at < anHour;

export function rememberLater(release: string, at = Date.now()): void {
  storage.set(storageKeys.updateLater, JSON.stringify({ release, at }));
}

function laterAt(wanted: string): number {
  const { release, at } = read(storageKeys.updateLater);
  return release === wanted && typeof at === 'number' ? at : 0;
}

export function noticeLater(release: string, now = Date.now()): void {
  const since = now - laterAt(release);
  if (since < 0 || since >= aDay) rememberLater(release, now);
}

type Question = {
  readonly release: string;
  readonly cameAt: number;
  readonly putOffAt?: number | undefined;
};

export function mayAsk({ release, cameAt, putOffAt = 0 }: Question, now = Date.now()): boolean {
  const last = Math.max(laterAt(release), putOffAt);
  return last > now || cameAt - last >= anHour;
}

export function rememberPlace(path: string, at = Date.now()): void {
  storage.set(storageKeys.updatePlace, JSON.stringify({ path, at }));
}

export const forgetPlace = (): void => storage.delete(storageKeys.updatePlace);

export function placeBeforeUpdate(now = Date.now()): string | undefined {
  const { path, at } = read(storageKeys.updatePlace);
  return typeof path === 'string' && path.startsWith('/') && isLately(at, now) ? path : undefined;
}

export function rememberStart(release: string, at = Date.now()): void {
  storage.set(storageKeys.updateBegan, JSON.stringify({ release, at }));
}

export function lastTook(own: string | null, now = Date.now()): number | undefined {
  const { release, at } = read(storageKeys.updateBegan);
  if (own !== null && release === own) {
    storage.delete(storageKeys.updateBegan);
    if (isLately(at, now)) storage.set(storageKeys.updateTook, now - at);
  }
  return storage.getNumber(storageKeys.updateTook);
}
