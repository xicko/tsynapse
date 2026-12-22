import { storage } from '@/storage/storage';

import type { TransferRecord } from './transfer';

const prefix = 'transfer/';
const kinds: ReadonlySet<unknown> = new Set(['upload', 'download']);

function isRecord(value: unknown): value is TransferRecord {
  if (typeof value !== 'object' || value === null) return false;
  const { id, kind, hubUrl, name, sizeBytes } = value as Partial<Record<string, unknown>>;
  return (
    kinds.has(kind) &&
    [id, hubUrl, name].every((text) => typeof text === 'string') &&
    typeof sizeBytes === 'number'
  );
}

function read(key: string): readonly TransferRecord[] {
  try {
    const value: unknown = JSON.parse(storage.getString(key) ?? '');
    return isRecord(value) ? [value] : [];
  } catch {
    return [];
  }
}

export function savedTransfers(): readonly TransferRecord[] {
  return storage
    .getAllKeys()
    .filter((key) => key.startsWith(prefix))
    .flatMap(read)
    .sort((one, other) => one.startedAt - other.startedAt);
}

export function saveTransfer(record: TransferRecord): void {
  storage.set(prefix + record.id, JSON.stringify(record));
}

export function forgetTransfer(transferId: string): void {
  storage.delete(prefix + transferId);
}
