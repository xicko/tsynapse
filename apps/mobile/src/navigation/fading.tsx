import { motion, settle } from '@tsynapse/ui';
import type { ReactNode } from 'react';
import type { StyleProp, ViewStyle } from 'react-native';
import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';

const curve = cubicBezier(...settle);

type FadingProps = {
  readonly shown: boolean;
  readonly testID?: string;
  readonly style?: StyleProp<ViewStyle>;
  readonly children: ReactNode;
};

export function Fading({ shown, testID, style, children }: FadingProps) {
  const duration = useReducedMotion() ? 0 : motion.standard;
  return (
    <Animated.View
      testID={shown ? testID : undefined}
      style={[
        style,
        {
          opacity: shown ? 1 : 0,
          transitionProperty: 'opacity',
          transitionDuration: duration,
          transitionTimingFunction: curve,
        },
      ]}
    >
      {children}
    </Animated.View>
  );
}
