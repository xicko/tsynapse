import { useLocalSearchParams } from 'expo-router';
import { useDeferredValue, useState } from 'react';

import { leastForDetails, useFitsTwo } from '@/navigation/details/use-list-width';
import { useContentSize, useLayoutStore } from '@/navigation/layout-store';
import { canDivide } from '@/navigation/split/can-divide';
import { drawn, limitsOf } from '@/navigation/split/layout';
import type { Split } from '@/navigation/split/split-view';

import type { DropZone } from './drop-session';
import { changeSides } from './shown-sides';
import { addressOf, chosen, inOrder, keyOf, sidesIn, without } from './sides';
import { stablePlaces } from './stable-places';

const half = 50;

function useDrawnSides() {
  const now = sidesIn(useLocalSearchParams());
  const written = useDeferredValue(new URLSearchParams(addressOf(now)).toString());
  const sides = inOrder(sidesIn(Object.fromEntries(new URLSearchParams(written))));
  return canDivide ? sides : sides.filter(({ isActive }) => isActive);
}

function useStablePlaces(shown: readonly string[]) {
  const [known, setKnown] = useState(() => stablePlaces([], shown));
  const places = stablePlaces(known, shown);
  if (places !== known) setKnown(places);
  return places;
}

function useShare(room: number) {
  const chosenShare = useLayoutStore((state) => state.leftShare);
  const setWidth = useLayoutStore((state) => state.setWidth);
  const keepWidth = useLayoutStore((state) => state.keepWidth);
  const [isHeld, setIsHeld] = useState(false);
  const least = (leastForDetails / room) * 100;
  const change = (share: number, held: boolean) => {
    setIsHeld(held);
    setWidth('leftShare', share);
    if (!held) keepWidth('leftShare');
  };
  return { share: Math.min(100 - least, Math.max(least, chosenShare ?? half)), isHeld, change };
}

const halves: readonly DropZone[] = [
  { place: 'left', left: 0, width: half },
  { place: 'right', left: half, width: half },
];
const whole: DropZone = { place: undefined, left: 0, width: 100 };

export function useSides() {
  const room = useContentSize();
  const { share, isHeld, change } = useShare(room.width);
  const drawnSides = useDrawnSides();
  const places = useStablePlaces(drawnSides.map(({ address }) => keyOf(address)));
  const fits = useFitsTwo() && canDivide;
  const isDivided = fits && drawnSides.length > 1;
  const sides = drawnSides.map((side, at) => ({ ...side, id: places[at]?.id ?? side.place }));
  const active = sides.find(({ isActive }) => isActive);
  const [first, second] = sides;
  const { areas, lines } = drawn(
    isDivided && first && second
      ? { direction: 'right', share, first: first.id, second: second.id }
      : (active?.id ?? ''),
  );
  const placeOfSide = (id: string) => sides.find((side) => side.id === id)?.place ?? 'left';

  const split: Split = {
    activeId: active?.id,
    areas,
    lines,
    isHeld,
    show: (id) => changeSides((now) => chosen(now, placeOfSide(id))),
    leave: (id) => changeSides((now) => without(now, placeOfSide(id))),
    limitsOf: (line) => limitsOf(line, room, { width: leastForDetails, height: 0 }),
    hold: (_, next) => change(next, true),
    letGo: (_, next) => change(next, false),
  };
  return {
    split,
    isDivided,
    zones: isDivided
      ? sides.map(({ id, place }) => ({ ...whole, ...areas.get(id), place }))
      : fits
        ? halves
        : [whole],
    sides: sides.map((side) => {
      const area = areas.get(side.id);
      return {
        ...side,
        isShown: area !== undefined,
        width: (room.width * (area?.width ?? 100)) / 100,
      };
    }),
  };
}

export type ShownSide = ReturnType<typeof useSides>['sides'][number];
