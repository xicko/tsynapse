import type { KeptDocument } from 'tsynapse-native';

import { storage } from '@/storage/storage';

const prefix = 'chosen-file/';

function isDocument(value: unknown): value is KeptDocument {
  if (typeof value !== 'object' || value === null) return false;
  const { uri, sizeBytes } = value as Partial<Record<string, unknown>>;
  return typeof uri === 'string' && typeof sizeBytes === 'number';
}

export function documentOf(transferId: string): KeptDocument | undefined {
  try {
    const value: unknown = JSON.parse(storage.getString(prefix + transferId) ?? '');
    return isDocument(value) ? value : undefined;
  } catch {
    return undefined;
  }
}

export function keepDocument(
  transferId: string,
  { uri, sizeBytes, modifiedAt }: KeptDocument,
): void {
  storage.set(prefix + transferId, JSON.stringify({ uri, sizeBytes, modifiedAt }));
}

export function forgetDocument(transferId: string): void {
  storage.delete(prefix + transferId);
}

export function idsOfDocuments(): readonly string[] {
  return storage
    .getAllKeys()
    .filter((key) => key.startsWith(prefix))
    .map((key) => key.slice(prefix.length));
}
