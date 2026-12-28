import { use, useEffect, useEffectEvent, useRef, useState } from 'react';
import type { NativeScrollEvent, NativeSyntheticEvent } from 'react-native';

import { HasKeyboard } from '@/navigation/details/side';

import type { Seen } from '../shown/shown-rows';
import { useUnfoldedStore } from '../text/unfolded-store';

const endZone = 40;
const slack = 4;
const ownCorrection = 2;

export type ListHandle = {
  readonly scrollToEnd: () => void;
  readonly stayAtEnd: () => void;
  readonly seen: () => readonly Seen[];
  readonly putAt: (place: Seen) => void;
};

export type ListSize = { readonly viewport: number; readonly content: number };

export type ScrollPlace = ListSize & { readonly offset: number };

export function placeOf({ nativeEvent }: NativeSyntheticEvent<NativeScrollEvent>): ScrollPlace {
  return {
    offset: nativeEvent.contentOffset.y,
    viewport: nativeEvent.layoutMeasurement.height,
    content: nativeEvent.contentSize.height,
  };
}

export function useFollowEnd(opensAtEnd = true) {
  const list = useRef<ListHandle>(null);
  const known = useRef({
    offset: 0,
    left: 0,
    content: 0,
    viewport: 0,
    following: opensAtEnd,
    isHeld: false,
  });
  const [following, setFollowing] = useState(opensAtEnd);

  const follow = (next: boolean) => {
    known.current.following = next;
    setFollowing(next);
  };

  const hasKeyboard = use(HasKeyboard);
  const standStill = useEffectEvent(() => {
    if (hasKeyboard) follow(false);
  });
  useEffect(() => useUnfoldedStore.subscribe(() => standStill()), []);

  const goOn = () => {
    const { following: isFollowing, isHeld } = known.current;
    if (isFollowing && !isHeld) list.current?.stayAtEnd();
  };

  return {
    list,
    following,
    isFollowing: () => known.current.following,
    moved: ({ offset, viewport, content }: ScrollPlace): boolean => {
      const left = content - viewport - offset;
      const grown = viewport - known.current.viewport;
      const shorter = Math.max(0, known.current.content - content);
      const byItself = shorter + Math.max(0, grown) + ownCorrection;
      const gone = left - Math.max(0, -grown);
      const movedUp = offset < known.current.offset - byItself - 1 && gone > known.current.left + 1;
      const isSmallStep =
        !movedUp &&
        offset < known.current.offset &&
        grown === 0 &&
        content === known.current.content;
      Object.assign(known.current, { content, viewport }, isSmallStep ? {} : { offset, left });
      if (movedUp) follow(gone <= slack);
      else if (left <= endZone) follow(true);
      return movedUp;
    },
    held: (isHeld: boolean) => {
      known.current.isHeld = isHeld;
      goOn();
    },
    resized: (size?: ListSize) => {
      if (size && size.viewport > 0 && size.content > 0 && size.content <= size.viewport) {
        follow(true);
      }
      goOn();
    },
    jumpToEnd: () => {
      follow(true);
      list.current?.scrollToEnd();
    },
  };
}
