import { bringAlong } from '@/storage/bring-along';
import { isRecord } from '@/storage/is-record';
import { storage, storageKeys } from '@/storage/storage';

const readers = new Set<() => void>();

export function readAgainWhenHubMoves(read: () => void): void {
  readers.add(read);
}

function savedPlaces(): Readonly<Record<string, unknown>> {
  try {
    const saved: unknown = JSON.parse(storage.getString(storageKeys.hubPlaces) ?? '{}');
    return isRecord(saved) ? saved : {};
  } catch {
    return {};
  }
}

export function placeOfHub(hubId: string): string | undefined {
  const place = savedPlaces()[hubId];
  return typeof place === 'string' ? place : undefined;
}

export function rememberPlace(hubUrl: string, hubId: string): void {
  const others = Object.entries(savedPlaces()).filter(
    ([id, place]) => id !== hubId && place !== hubUrl,
  );
  storage.set(
    storageKeys.hubPlaces,
    JSON.stringify(Object.fromEntries([...others, [hubId, hubUrl]])),
  );
}

export function bringWorkAlong(from: string, to: string): void {
  bringAlong(from, to);
  for (const read of readers) read();
  const hubId = Object.entries(savedPlaces()).find(([, place]) => place === from)?.[0];
  if (hubId !== undefined) rememberPlace(to, hubId);
}
