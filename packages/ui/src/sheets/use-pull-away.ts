import { usePanGesture } from 'react-native-gesture-handler';
import { Easing, useAnimatedStyle, useSharedValue, withTiming } from 'react-native-reanimated';
import { scheduleOnRN } from 'react-native-worklets';

import { motion, settle } from '../theme/motion';

const pull = 8;
const farEnough = 96;
const fastEnough = 900;
const calmly = { duration: motion.standard, easing: Easing.bezier(...settle) };

export function usePullAway(enabled: boolean, leave: () => Promise<boolean>) {
  const pulled = useSharedValue(0);
  const goAway = async () => {
    if (!(await leave())) pulled.set(withTiming(0, calmly));
  };
  const gesture = usePanGesture({
    enabled,
    activeOffsetY: pull,
    onUpdate: ({ translationY }) => pulled.set(Math.max(0, translationY)),
    onDeactivate: ({ translationY, velocityY, canceled }) => {
      const isAway = translationY > farEnough || velocityY > fastEnough;
      if (isAway && !canceled) scheduleOnRN(goAway);
      else pulled.set(withTiming(0, calmly));
    },
  });
  const style = useAnimatedStyle(() => ({ transform: [{ translateY: pulled.get() }] }));
  return { gesture, style };
}
