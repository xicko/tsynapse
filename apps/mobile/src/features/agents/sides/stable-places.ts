export type StablePlace = { readonly id: string; readonly shows: string };

const ids = ['a', 'b'] as const;

export function stablePlaces(
  before: readonly StablePlace[],
  shown: readonly string[],
): readonly StablePlace[] {
  if (before.length === shown.length && before.every(({ shows }, at) => shows === shown[at])) {
    return before;
  }
  const stays = before.filter(({ shows }) => shown.includes(shows));
  const free = ids.filter((id) => !stays.some((place) => place.id === id));
  return shown.map(
    (shows) => stays.find((place) => place.shows === shows) ?? { id: free.shift() ?? shows, shows },
  );
}
