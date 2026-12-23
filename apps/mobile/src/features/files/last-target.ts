import { storage, storageKeys } from '@/storage/storage';

import type { Recipient } from './transfers/transfer';

export type LastTarget = { readonly recipient?: Recipient | undefined };

const keyOf = (hubUrl: string) => `${storageKeys.lastFileTarget}/${hubUrl}`;

function isRecipient(value: unknown): value is Recipient {
  if (typeof value !== 'object' || value === null) return false;
  const { id, name } = value as Partial<Record<string, unknown>>;
  return typeof id === 'string' && typeof name === 'string';
}

export function lastTarget(hubUrl: string): LastTarget | undefined {
  try {
    const kept: unknown = JSON.parse(storage.getString(keyOf(hubUrl)) ?? '');
    if (typeof kept !== 'object' || kept === null) return undefined;
    const { recipient } = kept as { readonly recipient?: unknown };
    return isRecipient(recipient) ? { recipient } : {};
  } catch {
    return undefined;
  }
}

export function rememberTarget(hubUrl: string, recipient: Recipient | undefined): void {
  const kept = recipient && { id: recipient.id, name: recipient.name, way: recipient.way };
  storage.set(keyOf(hubUrl), JSON.stringify({ recipient: kept }));
}
