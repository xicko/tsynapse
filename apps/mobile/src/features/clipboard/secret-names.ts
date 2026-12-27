import { t } from '@lingui/core/macro';
import type { SecretKind } from './clip-queries';

const names: Readonly<Record<SecretKind, string>> = {
  code: t`a one-time code`,
  key: t`a key`,
  password: t`a password`,
};

const isKnown = (kind: string): kind is SecretKind => kind in names;

export const nameOfSecret = (kind: string): string => (isKnown(kind) ? names[kind] : t`a secret`);
