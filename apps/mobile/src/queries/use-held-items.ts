import { useState } from 'react';

import type { FeedItem } from './feed-pages';

const startEdge = 16;

type HeldItems<Item> = {
  readonly items: readonly Item[] | undefined;
  readonly waiting: number;
  readonly reading: boolean;
  readonly followScroll: (offset: number) => void;
  readonly release: () => void;
};

export function useHeldItems<Item extends FeedItem>(
  latest: readonly Item[] | undefined,
): HeldItems<Item> {
  const [heldAt, setHeldAt] = useState<string>();
  const firstShown = heldAt === undefined ? 0 : (latest?.findIndex(({ id }) => id <= heldAt) ?? 0);
  const waiting = Math.max(firstShown, 0);

  return {
    items: waiting > 0 ? latest?.slice(waiting) : latest,
    waiting,
    reading: heldAt !== undefined,
    followScroll: (offset) => {
      if (offset <= startEdge) setHeldAt(undefined);
      else setHeldAt((held) => held ?? latest?.[0]?.id);
    },
    release: () => setHeldAt(undefined),
  };
}
