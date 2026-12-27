import { closestFirst } from '@tsynapse/ui';

import type { Entry } from './entry';

const mostFound = 30;

const foundBy = ({ label, detail = '', words = '', kind }: Entry) => ({
  name: label,
  others: `${detail} ${words} ${kind}`,
});

export function findEntries(entries: readonly Entry[], typed: string): readonly Entry[] {
  return closestFirst(entries, typed, foundBy).slice(0, mostFound);
}
