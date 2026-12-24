import { useIsFocused } from 'expo-router';
import { useEffect, useEffectEvent } from 'react';

import type { EarlierEvents } from './timeline';
import type { useFollowEnd } from './use-follow-end';

export const keptWithoutReader = 5 * 60_000;

export function useForgetEarlier(
  { loaded, forget }: EarlierEvents,
  { following, jumpToEnd }: ReturnType<typeof useFollowEnd>,
) {
  const isShown = useIsFocused();
  const isRead = isShown && !following;
  const forgetThem = useEffectEvent(() => {
    forget();
    jumpToEnd();
  });

  useEffect(() => {
    if (!loaded || isRead) return undefined;
    const timer = setTimeout(() => forgetThem(), keptWithoutReader);
    return () => clearTimeout(timer);
  }, [loaded, isRead]);
}
