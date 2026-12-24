import type { ReactNode } from 'react';
import type { StyleProp, ViewStyle } from 'react-native';
import Animated, { css, cubicBezier, useReducedMotion } from 'react-native-reanimated';

import { motion, settle } from '../theme/motion';

const curve = cubicBezier(...settle);
const appearing = css.keyframes({ from: { opacity: 0 }, to: { opacity: 1 } });

type FadeInProps = {
  readonly after?: number;
  readonly still?: boolean;
  readonly quick?: boolean;
  readonly style?: StyleProp<ViewStyle>;
  readonly children: ReactNode;
};

export function FadeIn({ after = 0, still = false, quick = false, style, children }: FadeInProps) {
  const isCalm = useReducedMotion();
  const animation =
    still || isCalm
      ? {}
      : {
          animationName: appearing,
          animationDuration: quick ? motion.quick : motion.standard,
          animationDelay: after,
          animationTimingFunction: curve,
          animationFillMode: 'backwards' as const,
        };
  return <Animated.View style={[style, animation]}>{children}</Animated.View>;
}
