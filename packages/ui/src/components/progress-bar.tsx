import { View as Group } from 'react-native';
import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';
import { View } from 'tamagui';

import { motion, settle } from '../theme/motion';

import { fullnessOf } from './fullness';

const curve = cubicBezier(...settle);
const usualHeight = 6;
const thinHeight = 3;
const all = 100;

const colorOf = { accent: '$accent', quiet: '$borderStrong', success: '$success' } as const;
const colorWhenUsed = { calm: '$textMuted', close: '$warningText', full: '$dangerText' } as const;

type ProgressBarProps = {
  readonly percent: number;
  readonly label?: string;
  readonly tone?: keyof typeof colorOf | 'used';
  readonly thin?: boolean;
};

export function ProgressBar({ percent, label, tone = 'accent', thin = false }: ProgressBarProps) {
  const duration = useReducedMotion() ? 0 : motion.relaxed;
  const height = thin ? thinHeight : usualHeight;
  const rounded = height / 2;
  const shown = Math.min(all, Math.max(0, percent));
  const about = label
    ? ({
        accessible: true,
        role: 'progressbar',
        'aria-label': label,
        'aria-valuemin': 0,
        'aria-valuemax': all,
        'aria-valuenow': shown,
      } as const)
    : { 'aria-hidden': true };
  return (
    <Group {...about}>
      <View height={height} rounded={rounded} overflow="hidden" bg="$control">
        <Animated.View
          style={{
            width: `${shown}%`,
            transitionProperty: 'width',
            transitionDuration: duration,
            transitionTimingFunction: curve,
          }}
        >
          <View
            height={height}
            rounded={rounded}
            bg={tone === 'used' ? colorWhenUsed[fullnessOf(shown)] : colorOf[tone]}
          />
        </Animated.View>
      </View>
    </Group>
  );
}
