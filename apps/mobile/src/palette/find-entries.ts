import type { Entry } from './entry';

const mostFound = 30;

const plain = (text: string) => text.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();

const wordsOf = (text: string) => plain(text).split(/[^\p{L}\p{N}]+/u);

function distanceOf({ label, detail = '', words = '', kind }: Entry, typed: string): number {
  const parts = typed.split(/\s+/);
  const name = plain(label);
  const everything = `${name} ${plain(`${detail} ${words} ${kind}`)}`;
  if (!parts.every((part) => everything.includes(part))) return Infinity;
  if (name.startsWith(typed)) return 0;
  const names = wordsOf(label);
  if (parts.every((part) => names.some((word) => word.startsWith(part)))) return 1;
  return parts.every((part) => name.includes(part)) ? 2 : 3;
}

export function findEntries(entries: readonly Entry[], typed: string): readonly Entry[] {
  const wanted = plain(typed).trim();
  return entries
    .map((entry) => ({ entry, distance: distanceOf(entry, wanted) }))
    .filter(({ distance }) => distance < Infinity)
    .sort((one, other) => one.distance - other.distance)
    .slice(0, mostFound)
    .map(({ entry }) => entry);
}
