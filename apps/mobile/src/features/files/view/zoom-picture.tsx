import { motion, settle } from '@tsynapse/ui';
import { StyleSheet, useWindowDimensions } from 'react-native';
import {
  GestureDetector,
  GestureHandlerRootView,
  useCompetingGestures,
  usePanGesture,
  usePinchGesture,
  useSimultaneousGestures,
  useTapGesture,
} from 'react-native-gesture-handler';
import Animated, {
  Easing,
  useAnimatedStyle,
  useSharedValue,
  withTiming,
} from 'react-native-reanimated';
import { scheduleOnRN } from 'react-native-worklets';

import { Picture } from './picture';
import { movedBy, zoomedTo, type Place } from './zoom';
import type { ZoomPictureProps } from './zoom-picture-props';

const closer = 2.5;
const farEnough = 120;
const fastEnough = 900;
const whole: Place = { scale: 1, x: 0, y: 0 };
const calmly = { duration: motion.standard, easing: Easing.bezier(...settle) };

export function ZoomPicture({ onLeave, ...picture }: ZoomPictureProps) {
  const frame = useWindowDimensions();
  const place = useSharedValue(whole);
  const start = useSharedValue({ place: whole, held: { x: 0, y: 0 } });

  const pinch = usePinchGesture({
    onActivate: ({ focalX, focalY }) => {
      start.set({ place: place.get(), held: { x: focalX, y: focalY } });
    },
    onUpdate: ({ focalX, focalY, scale }) => {
      const { place: from, held } = start.get();
      const pinched = { held, now: { x: focalX, y: focalY }, scale: from.scale * scale };
      place.set(zoomedTo(from, pinched, frame));
    },
  });
  const pan = usePanGesture({
    maxPointers: 1,
    onActivate: () => start.set({ place: place.get(), held: { x: 0, y: 0 } }),
    onUpdate: ({ translationX, translationY }) => {
      const { place: from } = start.get();
      const pulled = { ...from, y: translationY };
      const by = { x: translationX, y: translationY };
      place.set(from.scale === 1 ? pulled : movedBy(from, by, frame));
    },
    onDeactivate: ({ translationY, velocityY, canceled }) => {
      if (start.get().place.scale !== 1) return;
      const thrown = Math.abs(translationY) > farEnough || Math.abs(velocityY) > fastEnough;
      if (thrown && !canceled) scheduleOnRN(onLeave);
      else place.set(withTiming(whole, calmly));
    },
  });
  const doubleTap = useTapGesture({
    numberOfTaps: 2,
    onActivate: ({ x, y }) => {
      const from = place.get();
      const tapped = { held: { x, y }, now: { x, y }, scale: from.scale > 1 ? 1 : closer };
      place.set(withTiming(zoomedTo(from, tapped, frame), calmly));
    },
  });
  const gesture = useCompetingGestures(doubleTap, useSimultaneousGestures(pinch, pan));

  const placed = useAnimatedStyle(() => {
    const { scale, x, y } = place.get();
    return { transform: [{ translateX: x }, { translateY: y }, { scale }] };
  });
  return (
    <GestureHandlerRootView style={StyleSheet.absoluteFill}>
      <GestureDetector gesture={gesture}>
        <Animated.View style={StyleSheet.absoluteFill} collapsable={false}>
          <Animated.View style={[StyleSheet.absoluteFill, placed]}>
            <Picture {...picture} fit="contain" />
          </Animated.View>
        </Animated.View>
      </GestureDetector>
    </GestureHandlerRootView>
  );
}
