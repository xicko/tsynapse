import { useEffect } from 'react';
import Animated, {
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withTiming,
} from 'react-native-reanimated';
import { View } from 'tamagui';

import { onLevel } from './dictation';

const glide = { duration: 100 };
const calmEvery = 5;
const calmSteps = 4;

export function LevelMeter() {
  const isCalm = useReducedMotion();
  const level = useSharedValue(0);

  useEffect(() => {
    let shown: number | undefined;
    let loudest = 0;
    let heard = 0;
    return onLevel((share) => {
      if (!isCalm) {
        if (share !== shown) level.set(withTiming(share, glide));
        shown = share;
        return;
      }
      loudest = Math.max(loudest, share);
      heard += 1;
      if (heard % calmEvery !== 0) return;
      level.set(Math.ceil(loudest * calmSteps) / calmSteps);
      loudest = 0;
    });
  }, [isCalm, level]);

  const style = useAnimatedStyle(() => ({ transform: [{ scaleX: level.get() }] }));
  return (
    <View aria-hidden height="$1.5" rounded="$1" overflow="hidden" bg="$control">
      <Animated.View style={[{ transformOrigin: 'left' }, style]}>
        <View height="$1.5" rounded="$1" bg="$textMuted" />
      </Animated.View>
    </View>
  );
}
