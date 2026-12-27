import { useRef, type ComponentRef, type ReactNode } from 'react';
import { View as Frame } from 'react-native';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import Svg, { Circle } from 'react-native-svg';
import { useTheme, View } from 'tamagui';

import { useAwake } from '../motion/awake';
import { useInView } from '../motion/in-view';
import { openShare } from '../motion/ring-marks';
import { Turning } from '../motion/turning';
import { settleCurve } from '../theme/curves';
import { motion } from '../theme/motion';
import { scale } from '../theme/scale';

const AnimatedCircle = Animated.createAnimatedComponent(Circle);
const whole = 100;
const thinnest = scale.line.strong;
const thickness = 0.1;

const colors = { accent: 'accent', success: 'success', danger: 'danger' } as const;

type ProgressRingProps = {
  readonly percent: number | undefined;
  readonly label: string;
  readonly size?: number;
  readonly tone?: keyof typeof colors;
  readonly children?: ReactNode;
};

export function ProgressRing({
  percent,
  label,
  size = 48,
  tone = 'accent',
  children,
}: ProgressRingProps) {
  const theme = useTheme();
  const isCalm = useReducedMotion();
  const part = useRef<ComponentRef<typeof Frame>>(null);
  const isUnknown = percent === undefined;
  const isInView = useInView(part, isUnknown);
  const isAwake = useAwake();
  const shown = isUnknown ? openShare * whole : Math.min(whole, Math.max(0, percent));
  const line = Math.max(thinnest, size * thickness);
  const middle = size / 2;
  const radius = middle - line / 2;
  const around = 2 * Math.PI * radius;
  const ring = { cx: middle, cy: middle, r: radius, strokeWidth: line, fill: 'none' } as const;
  return (
    <Frame
      ref={part}
      accessible
      role="progressbar"
      aria-label={label}
      aria-busy={isUnknown}
      aria-valuemin={0}
      aria-valuemax={whole}
      {...(isUnknown ? {} : { 'aria-valuenow': Math.round(shown) })}
      style={{ width: size, height: size, flexShrink: 0 }}
    >
      <Turning turns={isUnknown && !isCalm} isRunning={isInView && isAwake}>
        <Svg aria-hidden width={size} height={size} viewBox={`0 0 ${size} ${size}`}>
          <Circle {...ring} stroke={theme.control.val} />
          <AnimatedCircle
            {...ring}
            strokeLinecap={shown > 0 ? 'round' : 'butt'}
            transform={`rotate(-90 ${middle} ${middle})`}
            stroke={theme[colors[tone]].val}
            animatedProps={{
              strokeDasharray: [(around * shown) / whole, around],
              transitionProperty: 'strokeDasharray',
              transitionDuration: isCalm ? 0 : motion.relaxed,
              transitionTimingFunction: settleCurve,
            }}
          />
        </Svg>
      </Turning>
      {children ? (
        <View aria-hidden position="absolute" inset={0} items="center" justify="center">
          {children}
        </View>
      ) : null}
    </Frame>
  );
}
