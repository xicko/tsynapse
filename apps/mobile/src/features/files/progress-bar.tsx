import { motion, settle } from '@tsynapse/ui';
import { View as Group } from 'react-native';
import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';
import { View } from 'tamagui';

const curve = cubicBezier(...settle);

type ProgressBarProps = {
  readonly label: string;
  readonly percent: number;
  readonly quiet?: boolean;
  readonly thin?: boolean;
};

export function ProgressBar({ label, percent, quiet = false, thin = false }: ProgressBarProps) {
  const duration = useReducedMotion() ? 0 : motion.relaxed;
  const height = thin ? 3 : 6;
  return (
    <Group
      accessible
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent}
    >
      <View height={height} rounded={3} overflow="hidden" bg="$control">
        <Animated.View
          style={{
            width: `${percent}%`,
            transitionProperty: 'width',
            transitionDuration: duration,
            transitionTimingFunction: curve,
          }}
        >
          <View height={height} rounded={3} bg={quiet ? '$borderStrong' : '$accent'} />
        </Animated.View>
      </View>
    </Group>
  );
}
