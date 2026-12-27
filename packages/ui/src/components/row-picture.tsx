import { useLayoutEffect, useRef, type ComponentRef } from 'react';
import { View } from 'tamagui';

import { pictures, type Picture, type PictureName } from '../theme/pictures';
import { growthOfPictures, linesOf, useRoomForPictures } from './room-for-pictures';
import { rowIcon } from './row-shape';

export type RowIcon = PictureName | Picture;

export function useTitleInRoom(title: string, hasPicture: boolean) {
  const { watch } = useRoomForPictures();
  const place = useRef<ComponentRef<typeof View>>(null);
  useLayoutEffect(
    () => (hasPicture ? watch(() => linesOf(place.current)) : undefined),
    [watch, title, hasPicture],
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
};

export function RowPicture({ icon, isWrong = false }: RowPictureProps) {
  const { shows } = useRoomForPictures();
  if (!icon || !shows) return null;
  const Shown = typeof icon === 'string' ? pictures[icon] : icon;
  return (
    <View aria-hidden shrink={0}>
      <Shown size={size()} color={isWrong ? '$dangerText' : '$textMuted'} />
    </View>
  );
}
