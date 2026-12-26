import type { SecretKind } from './clip-queries';

const names: Readonly<Record<SecretKind, string>> = {
  code: 'a one-time code',
  key: 'a key',
  password: 'a password',
};

const isKnown = (kind: string): kind is SecretKind => kind in names;

export const nameOfSecret = (kind: string): string => (isKnown(kind) ? names[kind] : 'a secret');
