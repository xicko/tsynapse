import type { Page } from './pages';

export type FeedItem = { readonly id: string };

export type Feed<Item> = { readonly pages: readonly Page<Item>[] };

export function feedItems<Item>(feed: Feed<Item>): readonly Item[] {
  return feed.pages.flatMap(({ items }) => items);
}

export function olderCursor<Item>(feed: Feed<Item> | undefined): string | undefined {
  return feed?.pages.at(-1)?.nextCursor;
}

export function joinNewest<Item extends FeedItem>(
  newest: readonly Page<Item>[],
  known: Feed<Item>,
): Feed<Item> | undefined {
  const lastPage = newest.at(-1);
  const oldestRead = lastPage?.items.at(-1);
  const knownItems = feedItems(known);
  const newestKnown = knownItems[0];
  if (!oldestRead || !lastPage?.nextCursor || !newestKnown) return { pages: newest };
  if (newestKnown.id < oldestRead.id) return undefined;
  const older = knownItems.filter(({ id }) => id < oldestRead.id);
  if (older.length === 0) return { pages: newest };
  return { pages: [...newest, { items: older, nextCursor: olderCursor(known) }] };
}
