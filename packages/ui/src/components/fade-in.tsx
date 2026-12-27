import type { ReactNode } from 'react';
import type { StyleProp, ViewStyle } from 'react-native';
import Animated, { css, useReducedMotion } from 'react-native-reanimated';

import { settleCurve } from '../theme/curves';
import { motion } from '../theme/motion';

const appearing = css.keyframes({ from: { opacity: 0 }, to: { opacity: 1 } });

type FadeInProps = {
  readonly after?: number;
  readonly still?: boolean;
  readonly quick?: boolean;
  readonly waits?: boolean;
  readonly style?: StyleProp<ViewStyle>;
  readonly children: ReactNode;
};

export function FadeIn({
  after = 0,
  still = false,
  quick = false,
  waits = false,
  style,
  children,
}: FadeInProps) {
  const isCalm = useReducedMotion();
  const animation = waits
    ? { opacity: 0 }
    : still || isCalm
      ? {}
      : {
          animationName: appearing,
          animationDuration: quick ? motion.quick : motion.standard,
          animationDelay: after,
          animationTimingFunction: settleCurve,
          animationFillMode: 'backwards' as const,
        };
  return <Animated.View style={[style, animation]}>{children}</Animated.View>;
}
