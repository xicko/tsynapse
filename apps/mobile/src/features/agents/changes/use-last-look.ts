import type { AgentTurnList } from '@tsynapse/api';
import { useIsFocused } from 'expo-router';
import { useEffect, useState } from 'react';

import { useHub } from '@/hub/hub-session';

import { useAppVisible } from '../sessions/use-app-visible';

import { useLastLookStore, type Look } from './last-look-store';

type Known = Pick<AgentTurnList, 'since' | 'items'> | undefined;

function newsAfter(look: Look | undefined, list: Known): number | undefined {
  if (!list || !look || look.since !== list.since) return undefined;
  const { turn } = look;
  const isKnown = list.items.some(({ number, last }) => number <= turn && turn <= last);
  return isKnown && list.items.some(({ last }) => last > turn) ? turn : undefined;
}

export function useLastLook(sessionId: string, list: Known): number | undefined {
  const session = `${useHub().hubUrl}/${sessionId}`;
  const isVisible = useAppVisible();
  const isLooking = useIsFocused() && isVisible;
  const [looks, setLooks] = useState(() => {
    const last = useLastLookStore.getState().looks[session];
    return { wasLooking: isLooking, last, earlier: last };
  });
  if (looks.wasLooking !== isLooking) {
    setLooks({
      wasLooking: isLooking,
      last: isLooking ? useLastLookStore.getState().looks[session] : looks.last,
      earlier: isLooking && newsAfter(looks.last, list) ? looks.last : looks.earlier,
    });
  }
  const since = list?.since;
  const newest = list?.items.filter(({ endedAt }) => endedAt).at(-1)?.last;
  useEffect(() => {
    if (isLooking && since && newest) {
      useLastLookStore.getState().look(session, { since, turn: newest });
    }
  }, [session, isLooking, since, newest]);
  return newsAfter(looks.last, list) ?? newsAfter(looks.earlier, list);
}
