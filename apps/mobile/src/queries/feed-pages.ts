import type { Page } from './pages';

export type FeedItem = { readonly id: string };

export type Feed<Item> = { readonly pages: readonly Page<Item>[] };

export function feedItems<Item>(feed: Feed<Item>): readonly Item[] {
  return feed.pages.flatMap(({ items }) => items);
}

export function olderCursor<Item>(feed: Feed<Item> | undefined): string | undefined {
  return feed?.pages.at(-1)?.nextCursor;
}

export function withNewest<Item extends FeedItem>(feed: Feed<Item>, item: Item): Feed<Item> {
  const [first, ...older] = feed.pages;
  if (!first || feedItems(feed).some(({ id }) => id === item.id)) return feed;
  const items = [
    ...first.items.filter(({ id }) => id > item.id),
    item,
    ...first.items.filter(({ id }) => id < item.id),
  ];
  return { pages: [{ ...first, items }, ...older] };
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
