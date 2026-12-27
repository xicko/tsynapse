import { useLayoutEffect, useRef, type ComponentRef, type ReactNode } from 'react';
import { View } from 'tamagui';

import { pictures, type Picture, type PictureName } from '../theme/pictures';
import { growthOfPictures, linesOf, useRoomForPictures } from './room-for-pictures';
import { rowIcon } from './row-shape';

const none = { picture: 'none' } as const;

export type NoPicture = typeof none;
export type RowIcon = PictureName | Picture | NoPicture;

export const withoutPicture: (reason: string) => NoPicture = () => none;

export type PictureOrLeading =
  | { readonly icon: RowIcon; readonly leading?: undefined }
  | { readonly icon?: undefined; readonly leading: ReactNode };

export const hasPicture = (icon: RowIcon | undefined): icon is PictureName | Picture =>
  icon !== undefined && icon !== none;

export function useLinesInRoom(words: string, icon: RowIcon | undefined) {
  const { watch } = useRoomForPictures();
  const place = useRef<ComponentRef<typeof View>>(null);
  const counts = hasPicture(icon);
  useLayoutEffect(
    () => (counts ? watch(() => linesOf(place.current)) : undefined),
    [watch, words, counts],
  );
  return place;
}

const size = () => rowIcon * growthOfPictures();

export function RoomOfPicture() {
  const { shows } = useRoomForPictures();
  return shows ? <View width={size()} shrink={0} /> : null;
}

type RowPictureProps = {
  readonly icon: RowIcon | undefined;
  readonly isWrong?: boolean;
  readonly isChosen?: boolean;
};

export function RowPicture({ icon, isWrong = false, isChosen = false }: RowPictureProps) {
  const { shows } = useRoomForPictures();
  if (!shows || !hasPicture(icon)) return null;
  const Shown = typeof icon === 'string' ? pictures[icon] : icon;
  const quiet = isChosen ? '$accentText' : '$textMuted';
  return (
    <View aria-hidden shrink={0}>
      <Shown size={size()} color={isWrong ? '$dangerText' : quiet} />
    </View>
  );
}
