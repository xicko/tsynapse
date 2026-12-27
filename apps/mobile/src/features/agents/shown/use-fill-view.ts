import { useEffect, useRef } from 'react';

import type { EarlierEvents } from '../sessions/timeline';
import type { ListSize, useFollowEnd } from '../sessions/use-follow-end';

import { useShownWorkStore } from './shown-work';

const mostPages = 3;

export function useFillView(
  { available, failed, loading, load }: EarlierEvents,
  { resized }: ReturnType<typeof useFollowEnd>,
) {
  const hidesWork = useShownWorkStore(({ shown }) => shown === 'answers');
  const pages = useRef(0);
  useEffect(() => {
    pages.current = 0;
  }, [hidesWork]);

  return (size?: ListSize) => {
    resized(size);
    if (!hidesWork || !size || size.viewport === 0 || size.content > size.viewport) return;
    if (!available || failed || loading || pages.current >= mostPages) return;
    pages.current += 1;
    load();
  };
}
