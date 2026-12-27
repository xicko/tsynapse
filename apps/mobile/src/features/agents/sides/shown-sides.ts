import { router, useLocalSearchParams } from 'expo-router';
import { useLayoutEffect } from 'react';

import type { ShownAddress } from '@/components/keep-in-address';
import { leaveShown } from '@/navigation/details/leave-shown';
import { hasDetails } from '@/navigation/layout-store';

import {
  addressOf,
  changesTo,
  chosen,
  opened,
  placeOf,
  put,
  rewritten,
  sidesIn,
  without,
  type SidePlace,
  type Sides,
} from './sides';

let address: ShownAddress = {};

export const shownSides = (): Sides => sidesIn(address);

export function useTellAddress(): void {
  const shown = useLocalSearchParams();
  useLayoutEffect(() => {
    address = shown;
    return () => {
      address = {};
    };
  }, [shown]);
}

export function changeSides(change: (sides: Sides) => Sides): void {
  router.setParams(changesTo(change(shownSides())));
}

export const openAt = (sessionId: string, place: SidePlace): void =>
  changeSides((sides) => put(sides, sessionId, place));

export const openBeside = (sessionId: string): void =>
  changeSides((sides) => put(sides, sessionId, sides.other?.place ?? 'right'));

export const addressWith = (sessionId: string, view: string | undefined) => {
  const sides = shownSides();
  const place = placeOf(sides, sessionId);
  const shown = place ? chosen(sides, place) : opened(sides, { show: sessionId });
  return addressOf(rewritten(shown, shown.active, { view }));
};

export const leaveActiveSide = (): void =>
  changeSides(({ other }) => ({ active: other?.address ?? {} }));

export function leaveSession(sessionId: string): () => void {
  if (!hasDetails()) return () => undefined;
  const showNext = leaveShown();
  return () => {
    const sides = shownSides();
    const place = placeOf(sides, sessionId);
    if (place && sides.other) changeSides(() => without(sides, place));
    else if (place) showNext();
  };
}
