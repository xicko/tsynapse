import Animated, { css, useReducedMotion } from 'react-native-reanimated';
import { View } from 'tamagui';

const breathing = css.keyframes({ from: { opacity: 1 }, to: { opacity: 0.35 } });
const breath = 1_100;

export function Pulse() {
  const isStill = useReducedMotion();
  const animation = isStill
    ? {}
    : {
        animationName: breathing,
        animationDuration: breath,
        animationDirection: 'alternate' as const,
        animationIterationCount: 'infinite' as const,
        animationTimingFunction: 'ease-in-out' as const,
      };
  return (
    <Animated.View style={animation}>
      <View width={8} height={8} rounded="$round" bg="$infoText" />
    </Animated.View>
  );
}
