import type { Page } from '@/queries/pages';

type FeedOptions<Item, Result> = {
  readonly list: () => Promise<Page<Item>>;
  readonly idOf: (item: Item) => string;
  readonly describe: (items: readonly Item[]) => Promise<readonly Result[]> | readonly Result[];
};

type Known = { readonly ids: ReadonlySet<string>; readonly oldest: string };

export function createFeed<Item, Result>({ list, idOf, describe }: FeedOptions<Item, Result>) {
  let known: Known | undefined;

  return async function readNew(): Promise<readonly Result[]> {
    const { items, nextCursor } = await list();
    const ids = items.map(idOf);
    const before = known;
    const isNew = (id: string) => before && id > before.oldest && !before.ids.has(id);
    const results = await describe(items.filter((item) => isNew(idOf(item))));
    known = { ids: new Set(ids), oldest: nextCursor ? (ids.at(-1) ?? '') : '' };
    return results;
  };
}
