import { t } from '@lingui/core/macro';
import { ChevronLeft, ChevronRight } from '@tamagui/lucide-icons';
import { useDirection } from '@tamagui/use-direction';
import type { ReactNode } from 'react';
import { Platform, ScrollView } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { IconButton } from '../components/icon-button';

import { PageDots } from './page-dots';
import { useSlides } from './slides/use-slides';

type CarouselProps<Item> = {
  readonly label: string;
  readonly items: readonly Item[];
  readonly keyOf: (item: Item) => string;
  readonly show: (item: Item) => ReactNode;
};

const everyFrame = 16;
const outOfReach = Platform.OS === 'web' ? { inert: true } : { 'aria-hidden': true };

const described = (what: string) => (Platform.OS === 'web' ? { 'aria-roledescription': what } : {});

const placeOf = (one: number, count: number) => t`${one} of ${count}`;

export function Carousel<Item>({ label, items, keyOf, show }: CarouselProps<Item>) {
  const count = items.length;
  const { scroller, width, setWidth, page, go, follow, takeOver } = useSlides(count);
  const isMirrored = useDirection() === 'rtl';
  if (count === 0) return null;
  const [earlier, later] = [page - 1, page + 1];
  const [isFirst, isLast] = [page === 1, page === count];
  return (
    <YStack {...described('carousel')} role="group" aria-label={label} width="100%" gap="$1">
      <View
        overflow="hidden"
        onLayout={({ nativeEvent }) => setWidth(nativeEvent.layout.width)}
        {...{ onWheel: takeOver, onPointerDown: takeOver }}
      >
        <ScrollView
          ref={scroller}
          horizontal
          pagingEnabled
          showsHorizontalScrollIndicator={false}
          scrollEventThrottle={everyFrame}
          onScrollBeginDrag={takeOver}
          onScroll={({ nativeEvent }) => follow(nativeEvent.contentOffset.x)}
        >
          {items.map((item, index) => (
            <View
              key={keyOf(item)}
              {...described('slide')}
              {...(index === page - 1 ? {} : outOfReach)}
              role="group"
              aria-label={placeOf(index + 1, count)}
              width={width}
            >
              {show(item)}
            </View>
          ))}
        </ScrollView>
      </View>
      {count > 1 ? (
        <XStack items="center" justify="center" gap="$2">
          <IconButton
            large
            label={isFirst ? t`No earlier one` : t`Back to ${earlier} of ${count}`}
            icon={isMirrored ? ChevronRight : ChevronLeft}
            keepsFocus
            disabled={isFirst}
            onPress={() => go(earlier)}
          />
          <PageDots label={label} page={page} pages={count} onChange={go} />
          <IconButton
            large
            label={isLast ? t`No later one` : t`On to ${later} of ${count}`}
            icon={isMirrored ? ChevronLeft : ChevronRight}
            keepsFocus
            disabled={isLast}
            onPress={() => go(later)}
          />
        </XStack>
      ) : null}
    </YStack>
  );
}
