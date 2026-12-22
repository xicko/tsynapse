import { Platform } from 'react-native';
import Animated, { LinearTransition } from 'react-native-reanimated';
import { styled, YStack, type YStackProps } from 'tamagui';

import { touchTarget } from './arrange-tabs';

export const motionDuration = 300;

const AnimatedFrame = Animated.createAnimatedComponent(
  styled(YStack, {
    grow: 1,
    shrink: 1,
    minW: touchTarget,
    items: 'center',
    justify: 'center',
    py: '$3',
    gap: 4,
    cursor: 'pointer',
    pressStyle: { opacity: 0.7 },
  }),
);

const reachable = Platform.OS === 'web' ? { tabIndex: 0 as const } : { accessible: true };

export function BarButton(props: YStackProps) {
  return (
    <AnimatedFrame layout={LinearTransition.duration(motionDuration)} {...reachable} {...props} />
  );
}
