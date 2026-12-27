import { t } from '@lingui/core/macro';
import { ChevronLeft, ChevronRight } from '@tamagui/lucide-icons';
import { useDirection } from '@tamagui/use-direction';
import { useState } from 'react';
import { useWindowDimensions } from 'react-native';
import { getTokenValue, XStack } from 'tamagui';

import { Button } from '../components/button';
import { IconButton } from '../components/icon-button';

import { isCurrentPage } from './shown/current-page';
import { inside, shownPages } from './shown-pages';
import { Text } from '../components/text';

type PaginationProps = {
  readonly page: number;
  readonly pages: number;
  readonly label?: string;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly onChange: (page: number) => void;
};

const widthOfADigit = 9;
const arrows = 2;
const placesByWidth = [7, 5];
const inFull = (page: number) => page.toLocaleString('en');

function usePlaces(pages: number) {
  const { width: window, fontScale } = useWindowDimensions();
  const [width, setWidth] = useState(window);
  const target = Number(getTokenValue('$8', 'size'));
  const inset = 2 * Number(getTokenValue('$2', 'space'));
  const side = Math.max(target, inset + inFull(pages).length * widthOfADigit * fontScale);
  const room = (width - arrows * target) / side;
  const places = placesByWidth.find((some) => Math.min(some, pages) <= room);
  return { places, side, measure: setWidth };
}

export function Pagination({
  page: wanted,
  pages,
  label = t`Pages`,
  busy = false,
  disabled = false,
  onChange,
}: PaginationProps) {
  const { places, side, measure } = usePlaces(pages);
  const isMirrored = useDirection() === 'rtl';
  if (pages <= 1) return null;
  const page = inside(wanted, pages);
  return (
    <XStack
      role="navigation"
      aria-label={label}
      aria-busy={busy}
      width="100%"
      items="center"
      justify="center"
      onLayout={({ nativeEvent }) => measure(nativeEvent.layout.width)}
    >
      <IconButton
        large
        label={t`Previous page`}
        icon={isMirrored ? ChevronRight : ChevronLeft}
        keepsFocus={!disabled}
        disabled={disabled || page === 1}
        onPress={() => onChange(page - 1)}
      />
      {places === undefined ? (
        <Text grow={1} shrink={1} text="center" aria-live="polite" fontVariant={['tabular-nums']}>
          {t`Page ${{ page: inFull(page) }} of ${{ pages: inFull(pages) }}`}
        </Text>
      ) : (
        shownPages(page, pages, places).map((place) =>
          typeof place === 'number' ? (
            <Button
              key={place}
              look={place === page ? 'selected' : 'ghost'}
              width={side}
              height="$8"
              p="$0"
              aria-label={t`Page ${{ page: inFull(place) }}`}
              busy={busy && place === page}
              disabled={disabled}
              {...(place === page ? isCurrentPage : { onPress: () => onChange(place) })}
            >
              {inFull(place)}
            </Button>
          ) : (
            <Text key={place} aria-hidden width={side} text="center" color="$textMuted">
              …
            </Text>
          ),
        )
      )}
      <IconButton
        large
        label={t`Next page`}
        icon={isMirrored ? ChevronLeft : ChevronRight}
        keepsFocus={!disabled}
        disabled={disabled || page === pages}
        onPress={() => onChange(page + 1)}
      />
    </XStack>
  );
}
