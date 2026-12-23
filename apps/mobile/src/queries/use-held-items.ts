import { useState } from 'react';

import type { FeedItem } from './feed-pages';

const startEdge = 16;

type Held = {
  readonly newest: string;
  readonly oldest: string;
  readonly known: ReadonlySet<string>;
};

type HeldItems<Item> = {
  readonly items: readonly Item[] | undefined;
  readonly waiting: number;
  readonly late: number;
  readonly reading: boolean;
  readonly followScroll: (offset: number) => void;
  readonly release: () => void;
};

function hold(items: readonly FeedItem[] | undefined): Held | undefined {
  const newest = items?.[0]?.id;
  const oldest = items?.at(-1)?.id;
  if (!items || newest === undefined || oldest === undefined) return undefined;
  return { newest, oldest, known: new Set(items.map(({ id }) => id)) };
}

function withOlder(held: Held, items: readonly FeedItem[] | undefined): Held {
  const older = items?.filter(({ id }) => id < held.oldest) ?? [];
  const oldest = older.at(-1)?.id;
  if (oldest === undefined) return held;
  return { ...held, oldest, known: new Set([...held.known, ...older.map(({ id }) => id)]) };
}

export function useHeldItems<Item extends FeedItem>(
  latest: readonly Item[] | undefined,
  listId: string,
): HeldItems<Item> {
  const [saved, setHeld] = useState<Held>();
  const [heldFor, setHeldFor] = useState(listId);
  if (heldFor !== listId) {
    setHeldFor(listId);
    setHeld(undefined);
  }
  const held = saved && heldFor === listId ? withOlder(saved, latest) : undefined;
  if (held !== saved) setHeld(held);

  const known = held && latest?.filter(({ id }) => held.known.has(id));
  const newer = held ? (latest?.filter(({ id }) => id > held.newest).length ?? 0) : 0;
  const waiting = known && known.length > 0 ? (latest?.length ?? 0) - known.length : 0;

  return {
    items: waiting > 0 ? known : latest,
    waiting,
    late: waiting > 0 ? waiting - newer : 0,
    reading: held !== undefined,
    followScroll: (offset) => {
      if (offset <= startEdge) setHeld(undefined);
      else setHeld((before) => before ?? hold(latest));
    },
    release: () => setHeld(undefined),
  };
}
