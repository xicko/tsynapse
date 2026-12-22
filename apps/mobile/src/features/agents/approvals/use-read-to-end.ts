import { useRef, useState } from 'react';
import type { LayoutChangeEvent, NativeScrollEvent, NativeSyntheticEvent } from 'react-native';

const rounding = 2;

export function useReadToEnd() {
  const [reachedEnd, setReachedEnd] = useState(false);
  const measured = useRef({ viewport: 0, offset: 0, end: 0 });

  const update = (change: Partial<typeof measured.current>) => {
    Object.assign(measured.current, change);
    const { viewport, offset, end } = measured.current;
    if (viewport > 0 && end > 0 && offset + viewport + rounding >= end) setReachedEnd(true);
  };

  return {
    reachedEnd,
    scroller: {
      scrollEventThrottle: 16,
      onLayout: ({ nativeEvent }: LayoutChangeEvent) =>
        update({ viewport: nativeEvent.layout.height }),
      onScroll: ({ nativeEvent }: NativeSyntheticEvent<NativeScrollEvent>) =>
        update({
          offset: nativeEvent.contentOffset.y,
          viewport: nativeEvent.layoutMeasurement.height,
        }),
    },
    endMarker: {
      testID: 'request-end',
      onLayout: ({ nativeEvent }: LayoutChangeEvent) => update({ end: nativeEvent.layout.y }),
    },
  };
}
