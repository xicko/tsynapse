import { storage, storageKeys } from '@/storage/storage';

const keyOf = (hubUrl: string) => `${storageKeys.lastFileTarget}/${hubUrl}`;

export function lastTarget(hubUrl: string): string | undefined {
  return storage.getString(keyOf(hubUrl));
}

export function rememberTarget(hubUrl: string, recipientId: string | undefined): void {
  if (recipientId) storage.set(keyOf(hubUrl), recipientId);
  else storage.delete(keyOf(hubUrl));
}
