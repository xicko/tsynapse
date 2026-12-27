import { router, useIsFocused } from 'expo-router';
import { useEffect, useRef } from 'react';

import { useHasDetails } from '@/navigation/layout-store';

import { artifactsHref, sessionHref } from '../agent-routes';

import { shownSides } from './shown-sides';
import { keyOf } from './sides';

export function useShownWhenNarrow(): void {
  const hasDetails = useHasDetails();
  const isFocused = useIsFocused();
  const hadDetails = useRef(hasDetails);

  useEffect(() => {
    const isNarrowNow = hadDetails.current && !hasDetails;
    hadDetails.current = hasDetails;
    const { active } = shownSides();
    if (!isNarrowNow || !isFocused || !active.show) return;
    if (keyOf(active) !== keyOf({ show: active.show })) return;
    router.push((active.view ? artifactsHref : sessionHref)(active.show));
  }, [hasDetails, isFocused]);
}
