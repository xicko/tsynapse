import { useEffect, useEffectEvent, useLayoutEffect, useRef } from 'react';

import type { TimelineRow } from '../sessions/timeline-rows';
import type { useFollowEnd } from '../sessions/use-follow-end';

import { placeAfter, type Seen } from './shown-rows';
import { useShownWorkStore } from './shown-work';

type Before = { readonly seen: readonly Seen[]; readonly rows: readonly TimelineRow[] };

export function useKeepPlace(
  rows: readonly TimelineRow[],
  { list, isFollowing, jumpToEnd }: ReturnType<typeof useFollowEnd>,
) {
  const shown = useShownWorkStore((state) => state.shown);
  const before = useRef<Before>(undefined);
  const again = useRef(0);
  const look = useEffectEvent(() => {
    before.current = { seen: list.current?.seen() ?? [], rows };
  });

  useEffect(() => useShownWorkStore.subscribe(() => look()), []);

  const putBack = useEffectEvent(() => {
    const known = before.current;
    before.current = undefined;
    if (!known) return;
    const place = isFollowing() ? undefined : placeAfter(known.seen, known.rows, rows);
    const go = () => (place ? list.current?.putAt(place) : jumpToEnd());
    go();
    again.current = requestAnimationFrame(go);
  });

  useLayoutEffect(() => {
    putBack();
    return () => cancelAnimationFrame(again.current);
  }, [shown]);
}
