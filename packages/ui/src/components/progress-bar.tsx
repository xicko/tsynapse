import { useRef, type ComponentRef } from 'react';
import { View as Frame } from 'react-native';
import Animated, { css, useReducedMotion } from 'react-native-reanimated';
import { useDirection } from '@tamagui/use-direction';
import { View } from 'tamagui';

import { useAwake } from '../motion/awake';
import { useInView } from '../motion/in-view';
import { settleCurve } from '../theme/curves';
import { faded } from '../theme/faded';
import { motion } from '../theme/motion';
import { oneOff } from '../theme/one-off';
import { scale } from '../theme/scale';

import { fullnessOf } from './fullness';

const usualHeight = scale.size['1.5'];
const thinHeight = oneOff(3, 'it is a line below other words');
const all = 100;

const partOfUnknown = 30;
const onePass = 1_400;
const behind = (all / partOfUnknown) * all;
const passes = {
  ltr: css.keyframes({
    from: { transform: [{ translateX: `-${all}%` }] },
    to: { transform: [{ translateX: `${behind}%` }] },
  }),
  rtl: css.keyframes({
    from: { transform: [{ translateX: `${all}%` }] },
    to: { transform: [{ translateX: `-${behind}%` }] },
  }),
};

const colorOf = {
  accent: '$accent',
  calm: '$textMuted',
  danger: '$dangerText',
  quiet: '$borderStrong',
  success: '$success',
} as const;
const colorWhenUsed = { calm: '$textMuted', close: '$warningText', full: '$dangerText' } as const;

type PartProps = {
  readonly height: number;
  readonly bg:
    (typeof colorOf)[keyof typeof colorOf] | (typeof colorWhenUsed)['calm' | 'close' | 'full'];
};

function KnownPart({ share, height, bg }: PartProps & { readonly share: number }) {
  const missing = useDirection() === 'rtl' ? all - share : share - all;
  return (
    <Animated.View
      style={{
        transform: [{ translateX: `${missing}%` }],
        transitionProperty: 'transform',
        transitionDuration: useReducedMotion() ? 0 : motion.relaxed,
        transitionTimingFunction: settleCurve,
      }}
    >
      <View height={height} rounded={height / 2} bg={bg} />
    </Animated.View>
  );
}

function UnknownPart({ height, bg, runs }: PartProps & { readonly runs: boolean }) {
  const isCalm = useReducedMotion();
  const direction = useDirection();
  if (isCalm) return <View height={height} rounded={height / 2} opacity={faded.waiting} bg={bg} />;
  return (
    <Animated.View
      style={{
        width: `${partOfUnknown}%`,
        animationName: passes[direction],
        animationDuration: onePass,
        animationIterationCount: 'infinite',
        animationTimingFunction: 'ease-in-out',
        animationPlayState: runs ? 'running' : 'paused',
      }}
    >
      <View height={height} rounded={height / 2} bg={bg} />
    </Animated.View>
  );
}

type ProgressBarProps = {
  readonly percent: number | undefined;
  readonly label?: string;
  readonly tone?: keyof typeof colorOf | 'used';
  readonly thin?: boolean;
};

export function ProgressBar({ percent, label, tone = 'accent', thin = false }: ProgressBarProps) {
  const height = thin ? thinHeight : usualHeight;
  const isUnknown = percent === undefined;
  const part = useRef<ComponentRef<typeof Frame>>(null);
  const isInView = useInView(part, isUnknown);
  const isAwake = useAwake();
  const shown = Math.min(all, Math.max(0, percent ?? 0));
  const about = label
    ? ({
        accessible: true,
        role: 'progressbar',
        'aria-label': label,
        'aria-busy': isUnknown,
        'aria-valuemin': 0,
        'aria-valuemax': all,
        ...(isUnknown ? {} : { 'aria-valuenow': shown }),
      } as const)
    : { 'aria-hidden': true };
  const bg = tone === 'used' ? colorWhenUsed[fullnessOf(shown)] : colorOf[tone];
  return (
    <Frame ref={part} {...about}>
      <View height={height} rounded={height / 2} overflow="hidden" bg="$control">
        {isUnknown ? (
          <UnknownPart height={height} bg={bg} runs={isInView && isAwake} />
        ) : (
          <KnownPart height={height} bg={bg} share={shown} />
        )}
      </View>
    </Frame>
  );
}
