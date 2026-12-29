import { useEffect, useEffectEvent, useRef, useState } from 'react';
import type { LayoutChangeEvent, ScrollViewInstance } from 'react-native';
import { useReducedMotion } from 'react-native-reanimated';

const nextOnePeeks = 40;
const sameSpot = 1;

export type PlaceInRow = { readonly left: number; readonly width: number };

type Widths = Readonly<Record<string, number>>;

function placeOf(
  names: readonly string[],
  chosen: string | undefined,
  widths: Widths,
  beside: number,
): PlaceInRow | undefined {
  let left = beside;
  for (const name of names) {
    const width = widths[name];
    if (width === undefined) return undefined;
    if (name === chosen) return { left, width };
    left += width;
  }
  return undefined;
}

export function useChosenInView(names: readonly string[], chosen: string | undefined, beside = 0) {
  const isCalm = useReducedMotion();
  const row = useRef<ScrollViewInstance>(null);
  const passed = useRef(0);
  const put = useRef(0);
  const [widths, setWidths] = useState<Widths>({});
  const [seenWidth, setSeenWidth] = useState(0);
  const [first] = useState(chosen);
  const place = placeOf(names, chosen, widths, beside);
  const wholeWidth = names.reduce((sum, name) => sum + (widths[name] ?? 0), 2 * beside);
  const isPlaced = place !== undefined && seenWidth > 0;

  const show = useEffectEvent(() => {
    if (!place) return;
    const start = place.left - nextOnePeeks;
    const end = place.left + place.width + nextOnePeeks - seenWidth;
    const wanted = Math.min(Math.max(passed.current, end), start);
    const x = Math.max(0, Math.min(wanted, wholeWidth - seenWidth));
    if (x !== passed.current) row.current?.scrollTo({ x, animated: chosen !== first && !isCalm });
    passed.current = x;
    put.current = x;
  });

  const showAgain = useEffectEvent(() => {
    const isMovedByHand = Math.abs(passed.current - put.current) > sameSpot;
    if (!isMovedByHand) show();
  });

  useEffect(() => {
    if (isPlaced) show();
  }, [isPlaced, chosen]);

  useEffect(() => {
    if (isPlaced) showAgain();
  }, [isPlaced, place?.left, place?.width, wholeWidth, seenWidth]);

  return {
    place,
    setWidth: (name: string, width: number) =>
      setWidths((before) => (before[name] === width ? before : { ...before, [name]: width })),
    row: {
      ref: row,
      onLayout: ({ nativeEvent }: LayoutChangeEvent) => setSeenWidth(nativeEvent.layout.width),
      onScroll: ({ nativeEvent }: { nativeEvent: { contentOffset: { x: number } } }) => {
        passed.current = nativeEvent.contentOffset.x;
      },
    },
  };
}
