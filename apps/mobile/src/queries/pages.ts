import { infiniteQueryOptions, type InfiniteData, type QueryKey } from '@tanstack/react-query';

export type Page<Item> = {
  readonly items: readonly Item[];
  readonly nextCursor?: string;
  readonly known?: string | undefined;
};

type Cursor = string | undefined;
export type Pages<Item> = InfiniteData<Page<Item>, Cursor>;

type PagedQuery<Item> = {
  readonly queryKey: QueryKey;
  readonly fetchPage: (cursor: Cursor, signal: AbortSignal) => Promise<Page<Item>>;
};

export function pagedQueryOptions<Item>({ queryKey, fetchPage }: PagedQuery<Item>) {
  return infiniteQueryOptions({
    queryKey,
    queryFn: ({ pageParam, signal }) => fetchPage(pageParam, signal),
    initialPageParam: undefined as Cursor,
    getNextPageParam: (page) => page.nextCursor,
    select: (pages: Pages<Item>) => pages.pages.flatMap((page) => page.items),
  });
}

export function listedItems<Item>(
  lists: readonly (readonly [QueryKey, Pages<Item> | undefined])[],
): readonly Item[] {
  return lists.flatMap(([, list]) => list?.pages ?? []).flatMap(({ items }) => items);
}

export function withoutItem<Item extends { readonly id: string }>(id: string) {
  return (pages: Pages<Item> | undefined): Pages<Item> | undefined =>
    pages && {
      ...pages,
      pages: pages.pages.map((page) => ({
        ...page,
        items: page.items.filter((item) => item.id !== id),
      })),
    };
}
