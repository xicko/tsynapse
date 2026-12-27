import { t } from '@lingui/core/macro';
import { useLocalSearchParams, useNavigation } from 'expo-router';
import { useState } from 'react';

import { useContentSize, useHasSidebar } from '@/navigation/layout-store';
import { canDivide } from '@/navigation/split/can-divide';
import {
  addressOf,
  divided,
  drawn,
  fits,
  idsIn,
  layoutFrom,
  limitsOf,
  mostShown,
  moved,
  neighbourOf,
  replaced,
  titleHeight,
  without,
  type Arrow,
  type Direction,
  type Layout,
  type Line,
  type Size,
} from '@/navigation/split/layout';

import { useTerminalStore } from '../terminal-store';

const leastColumns = 40;
const leastRows = 10;
const besideText = 24;
const headerHeight = 64;
const aroundIt = ['left', 'up', 'right', 'down'] as const;

type TerminalRoute = {
  readonly setParams: (params: {
    readonly id: string | undefined;
    readonly view: string | undefined;
  }) => void;
};

function leastSizeAt(textSize: number): Size {
  return {
    width: leastColumns * textSize * 0.6 + besideText,
    height: leastRows * textSize * 1.2 + besideText + titleHeight,
  };
}

type SplitOptions = {
  readonly activeId: string | undefined;
  readonly isThere: (terminalId: string) => boolean;
};

function useRoom() {
  const { width, height } = useContentSize();
  const [measured, setMeasured] = useState<Size>();
  return { room: measured ?? { width, height: height - headerHeight }, setMeasured };
}

export function useSplit({ activeId, isThere }: SplitOptions) {
  const route = useNavigation<TerminalRoute>();
  const { view } = useLocalSearchParams<{ view?: string }>();
  const { room, setMeasured } = useRoom();
  const least = leastSizeAt(useTerminalStore((state) => state.textSize));
  const isWide = useHasSidebar() && canDivide;
  const [held, setHeld] = useState<{ readonly path: string; readonly share: number }>();

  const written = layoutFrom(view);
  const known = written && without(written, (id) => !isThere(id));
  const holdsActive =
    known !== undefined && activeId !== undefined && idsIn(known).includes(activeId);
  const whole: Layout | undefined = holdsActive ? known : activeId;
  const layout = whole && held ? moved(whole, held.path, held.share) : whole;
  const isShown = isWide && layout !== undefined && fits(layout, room, least);
  const { areas, lines } = drawn((isShown ? layout : activeId) ?? '');

  const go = (id: string | undefined, next: Layout | undefined) =>
    route.setParams({
      id,
      view: next === undefined || typeof next === 'string' ? undefined : addressOf(next),
    });

  const obstacleOf = (direction: Direction): string | undefined => {
    if (!whole || !activeId) return t`No terminal is shown`;
    if (idsIn(whole).length >= mostShown) return t`Up to ${mostShown} fit beside each other`;
    const next = divided(whole, activeId, { direction, added: '' });
    return fits(next, room, least) ? undefined : t`There is no space for another one`;
  };

  return {
    activeId,
    areas,
    lines,
    isWide,
    isDivided: areas.size > 1,
    isHeld: held !== undefined,
    shownIds: activeId === undefined ? [] : [...areas.keys()],
    measure: setMeasured,
    holds: (id: string) => whole !== undefined && idsIn(whole).includes(id),
    obstacleOf,
    show: (id: string) => {
      const isBeside = whole !== undefined && idsIn(whole).includes(id);
      go(id, isBeside || !whole || !activeId ? whole : replaced(whole, activeId, id));
    },
    add: (id: string, direction: Direction) => {
      if (!whole || !activeId || idsIn(whole).includes(id)) go(id, whole);
      else go(id, divided(whole, activeId, { direction, added: id }));
    },
    leave: (id: string) => {
      const rest = whole && without(whole, (other) => other === id);
      const nearest = aroundIt.map((arrow) => whole && neighbourOf(whole, id, arrow)).find(Boolean);
      go(id === activeId ? nearest : activeId, rest);
    },
    goTo: (arrow: Arrow) => {
      const next = whole && activeId ? neighbourOf(whole, activeId, arrow) : undefined;
      if (next) go(next, whole);
    },
    limitsOf: (line: Line) => limitsOf(line, room, least),
    hold: (path: string, share: number) => setHeld({ path, share }),
    letGo: (path: string, share: number) => {
      setHeld(undefined);
      if (whole) go(activeId, moved(whole, path, Math.round(share)));
    },
  };
}

export type Split = ReturnType<typeof useSplit>;
