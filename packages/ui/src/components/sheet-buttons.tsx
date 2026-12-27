import { useLayoutEffect, useRef, type ComponentRef, type ReactNode } from 'react';
import { useWindowDimensions } from 'react-native';
import { XStack } from 'tamagui';

import { SheetFooter } from '../sheets/sheet-footer';
import { pictures, type PictureName } from '../theme/pictures';
import { scale } from '../theme/scale';
import { Button, upToTwoLines, type ButtonProps } from './button';
import { pictureScale } from './button-parts';
import { useShowsDialogs } from './dialog-window';
import { boxOf } from './measured';
import {
  growthOfPictures,
  heightOfLine,
  RoomForPictures,
  useRoomForPictures,
} from './room-for-pictures';

const equalShare = { grow: 1, shrink: 1, flexBasis: 0, px: '$2' } as const;
const ownWidth = { ...equalShare, flexBasis: 'auto' } as const;
const natural = { minW: scale.size[11] } as const;
const aroundWords = scale.space[1];
const growsWithItsWords = { height: 'auto', minH: '$true', py: aroundWords } as const;
const largeText = 1.3;

const heightOfTwoLines = () =>
  Math.max(scale.size.true + aroundWords, 1.5 * heightOfLine() + 2 * aroundWords);

export function SheetButtons({ children }: { readonly children: ReactNode }) {
  return (
    <SheetFooter>
      <RoomForPictures inOneLine>
        <XStack gap="$3" justify="flex-end" flexWrap="wrap">
          {children}
        </XStack>
      </RoomForPictures>
    </SheetFooter>
  );
}

function useWordsInRoom(words: ReactNode) {
  const { shows, watch } = useRoomForPictures();
  const button = useRef<ComponentRef<typeof Button>>(null);
  useLayoutEffect(
    () =>
      watch(({ top }) => {
        const box = boxOf(button.current);
        if (!box) return 0;
        const isBelowAnother = box.top - top >= scale.size.true;
        const breaks = box.height >= heightOfTwoLines();
        return isBelowAnother || breaks ? 2 : 1;
      }),
    [watch, words],
  );
  return { shows, button };
}

type SheetButtonProps = Omit<ButtonProps, 'icon' | 'ref' | 'textProps'> & {
  readonly icon: PictureName;
};

export function SheetButton({ icon, ...props }: SheetButtonProps) {
  const { fontScale } = useWindowDimensions();
  const share = fontScale > largeText ? ownWidth : equalShare;
  const { shows, button } = useWordsInRoom(props.children);
  return (
    <Button
      {...(useShowsDialogs() ? natural : share)}
      {...growsWithItsWords}
      {...props}
      {...(shows ? { icon: pictures[icon], scaleIcon: pictureScale * growthOfPictures() } : {})}
      ref={button}
      textProps={upToTwoLines}
    />
  );
}
