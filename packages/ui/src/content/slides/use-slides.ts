import { useDirection } from '@tamagui/use-direction';
import { useEffect, useRef, useState } from 'react';
import { useWindowDimensions, type ScrollViewInstance } from 'react-native';
import { useReducedMotion } from 'react-native-reanimated';

import { inside } from '../shown-pages';

import { pageAt, placeOf } from './place-of';

export function useSlides(count: number) {
  const { width: window } = useWindowDimensions();
  const [width, setWidth] = useState(window);
  const [wanted, setPage] = useState(1);
  const scroller = useRef<ScrollViewInstance>(null);
  const goingTo = useRef<number>(undefined);
  const isMirrored = useDirection() === 'rtl';
  const isCalm = useReducedMotion();
  const page = inside(wanted, count);
  const last = useRef(page);

  useEffect(() => {
    last.current = page;
  }, [page]);

  useEffect(() => {
    const x = placeOf(last.current, { width, count, isMirrored });
    scroller.current?.scrollTo({ x, animated: false });
  }, [width, count, isMirrored]);

  const go = (next: number) => {
    const reached = inside(next, count);
    if (reached === page) return;
    goingTo.current = reached;
    setPage(reached);
    scroller.current?.scrollTo({
      x: placeOf(reached, { width, count, isMirrored }),
      animated: !isCalm,
    });
  };
  const follow = (place: number) => {
    const seen = pageAt(place, { width, count, isMirrored });
    if (goingTo.current === undefined) setPage(seen);
    else if (goingTo.current === seen) goingTo.current = undefined;
  };
  const takeOver = () => {
    goingTo.current = undefined;
  };

  return { scroller, width, setWidth, page, go, follow, takeOver };
}
