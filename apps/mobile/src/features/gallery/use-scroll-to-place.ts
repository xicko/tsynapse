import { boxOf } from '@tsynapse/ui';
import { useEffectEvent, useLayoutEffect, useRef, type ComponentRef } from 'react';
import type {
  LayoutChangeEvent,
  NativeScrollEvent,
  NativeSyntheticEvent,
  ScrollView,
} from 'react-native';
import type { YStack } from 'tamagui';

import { pageEdge } from '@/components/page-column';

import type { Places, PlaceOfShelf } from './shelves';

type Followed = { view: number; content: number; at: number | undefined; isOver: boolean };

const begun: Followed = { view: 0, content: 0, at: undefined, isOver: false };

export function useScrollToPlace(wanted: string | undefined) {
  const scroll = useRef<ComponentRef<typeof ScrollView>>(null);
  const content = useRef<ComponentRef<typeof YStack>>(null);
  const places: Places = useRef(new Map<string, PlaceOfShelf>());
  const followed = useRef<Followed>({ ...begun });

  const goThere = () => {
    const now = followed.current;
    if (now.isOver || !wanted) return;
    const start = boxOf(content.current);
    const box = boxOf(places.current.get(wanted));
    if (!start || !box) return;
    const last = Math.max(0, now.content - now.view);
    now.at = Math.min(Math.max(0, box.top - start.top - pageEdge), last);
    scroll.current?.scrollTo({ y: now.at, animated: false });
  };

  const beginAgain = useEffectEvent(() => {
    followed.current = { ...followed.current, at: undefined, isOver: false };
    goThere();
  });
  useLayoutEffect(() => beginAgain(), [wanted]);

  return {
    content,
    places,
    scroll: {
      ref: scroll,
      onLayout: ({ nativeEvent }: LayoutChangeEvent) => {
        followed.current.view = nativeEvent.layout.height;
        goThere();
      },
      onContentSizeChange: (_width: number, height: number) => {
        followed.current.content = height;
        goThere();
      },
      onScroll: ({ nativeEvent }: NativeSyntheticEvent<NativeScrollEvent>) => {
        const { at } = followed.current;
        if (at === undefined) return;
        followed.current.isOver ||= Math.abs(nativeEvent.contentOffset.y - at) > 1;
      },
    },
  };
}
