export type FoundBy = { readonly name: string; readonly others?: string };

const plain = (text: string) => text.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();

const wordsOf = (text: string) => plain(text).split(/[^\p{L}\p{N}]+/u);

function distanceOf({ name, others = '' }: FoundBy, typed: string): number {
  const parts = typed.split(/\s+/);
  const plainName = plain(name);
  const plainOthers = plain(others);
  const everything = `${plainName} ${plainOthers}`;
  if (!parts.every((part) => everything.includes(part))) return Infinity;
  if (plainName.startsWith(typed)) return 0;
  const names = wordsOf(name);
  if (parts.every((part) => names.some((word) => word.startsWith(part)))) return 1;
  const isClose = plainOthers.startsWith(typed) || parts.every((part) => plainName.includes(part));
  return isClose ? 2 : 3;
}

export function closestFirst<Item>(
  items: readonly Item[],
  typed: string,
  foundBy: (item: Item) => FoundBy,
): readonly Item[] {
  const wanted = plain(typed).trim();
  if (!wanted) return items;
  return items
    .map((item) => ({ item, distance: distanceOf(foundBy(item), wanted) }))
    .filter(({ distance }) => distance < Infinity)
    .sort((one, other) => one.distance - other.distance)
    .map(({ item }) => item);
}
