import { useRef, useState, type ComponentRef } from 'react';
import { Platform, View, type ViewStyle } from 'react-native';
import Animated, { css, cubicBezier, steps, useReducedMotion } from 'react-native-reanimated';
import Svg, { Circle, Path } from 'react-native-svg';
import { useTheme } from 'tamagui';

import { useAwake } from '../motion/awake';
import { useInView } from '../motion/in-view';
import {
  around,
  canvas,
  line,
  markOf,
  marks,
  openShare,
  radius,
  type MarkName,
  type RingState,
} from '../motion/ring-marks';
import { useTurnInStep } from '../motion/turn-in-step';
import { cooling, useDrawnState } from '../motion/use-drawn-state';
import { motion, settle } from '../theme/motion';

const AnimatedCircle = Animated.createAnimatedComponent(Circle);
const AnimatedPath = Animated.createAnimatedComponent(Path);

const curve = cubicBezier(...settle);
const turning = css.keyframes({ to: { transform: [{ rotate: '360deg' }] } });
const oneTurn = 950;
const stepsASecond = 30;
const pace = Platform.OS === 'web' ? 'linear' : steps(Math.round((oneTurn / 1000) * stepsASecond));
const markWaits = 120;
const middle = canvas / 2;
const viewBox = `0 0 ${canvas} ${canvas}`;
const over = { position: 'absolute', inset: 0 } as const satisfies ViewStyle;
const ring = { cx: middle, cy: middle, r: radius, strokeWidth: line, fill: 'none' } as const;
const fromTheTop = `rotate(-90 ${middle} ${middle})`;
const pen = { strokeWidth: line, strokeLinecap: 'round', strokeLinejoin: 'round' } as const;

const colors = {
  waiting: 'borderStrong',
  working: 'infoText',
  done: 'successText',
  failed: 'dangerText',
  stopped: 'textMuted',
} as const satisfies Record<RingState, string>;

function delayToTheClock(): number {
  return -(Date.now() % oneTurn);
}

function useTurnDelay(turns: boolean): number {
  const [turn, setTurn] = useState(() => ({ turns, delay: delayToTheClock() }));
  if (turn.turns !== turns) setTurn({ turns, delay: delayToTheClock() });
  return turn.delay;
}

type Tone = 'warningText' | 'textMuted';

const whole = { flexShrink: 0 } as const;

type LookProps = { readonly size: number; readonly color: string };

type StillRingProps = LookProps & { readonly mark: MarkName | undefined };

function StillRing({ size, color, mark }: StillRingProps) {
  return (
    <Svg width={size} height={size} viewBox={viewBox} style={whole} aria-hidden>
      <Circle {...ring} stroke={color} />
      {mark ? <Path d={marks[mark].path} {...pen} fill="none" stroke={color} /> : null}
    </Svg>
  );
}

type LivingRingProps = LookProps & {
  readonly state: RingState;
  readonly turns: boolean;
  readonly rests: boolean;
  readonly isCool: boolean;
  readonly isCalm: boolean;
};

function LivingRing({ size, color, state, turns, rests, isCool, isCalm }: LivingRingProps) {
  const { borderColor } = useTheme();
  const part = useRef<ComponentRef<typeof View>>(null);
  const isInView = useInView(part, turns && !rests);
  const isAwake = useAwake();
  const turningPart = useRef<ComponentRef<typeof Animated.View>>(null);
  const turnDelay = useTurnDelay(turns);
  const isRunning = isInView && isAwake && !rests;
  useTurnInStep({ part: turningPart, delay: turnDelay, isRunning: turns && isRunning });
  const mark = markOf(state);
  const [lastMark, setLastMark] = useState<MarkName>(mark ?? 'done');
  if (mark && mark !== lastMark) setLastMark(mark);
  const { path, length } = marks[mark ?? lastMark];
  const share = state === 'working' ? openShare : 1;
  const recolors = isCool ? cooling : motion.relaxed;
  const moves = (duration: number) => (isCalm ? 0 : duration);
  return (
    <View ref={part} aria-hidden style={[whole, { width: size, height: size }]}>
      <Animated.View
        ref={turningPart}
        style={[
          over,
          turns
            ? {
                animationName: turning,
                animationDuration: oneTurn,
                animationDelay: turnDelay,
                animationIterationCount: 'infinite',
                animationTimingFunction: pace,
                animationPlayState: isRunning ? 'running' : 'paused',
              }
            : {},
        ]}
      >
        <Svg width={size} height={size} viewBox={viewBox}>
          <Circle {...ring} stroke={borderColor.val} />
          <AnimatedCircle
            {...ring}
            strokeLinecap="round"
            transform={fromTheTop}
            animatedProps={{
              stroke: color,
              strokeDasharray: [around * share, around],
              transitionProperty: ['strokeDasharray', 'stroke'],
              transitionDuration: [moves(motion.relaxed), moves(recolors)],
              transitionTimingFunction: curve,
            }}
          />
        </Svg>
      </Animated.View>
      <View style={over}>
        <Svg width={size} height={size} viewBox={viewBox}>
          <AnimatedPath
            d={path}
            {...pen}
            fill="none"
            strokeDasharray={[length, length]}
            animatedProps={{
              stroke: color,
              strokeDashoffset: mark ? 0 : length,
              strokeOpacity: mark ? 1 : 0,
              transitionProperty: ['strokeDashoffset', 'strokeOpacity', 'stroke'],
              transitionDuration: [
                moves(mark ? motion.relaxed : motion.quick),
                moves(motion.quick),
                moves(recolors),
              ],
              transitionDelay: mark && !isCalm ? [markWaits, markWaits, 0] : 0,
              transitionTimingFunction: curve,
            }}
          />
        </Svg>
      </View>
    </View>
  );
}

type StateRingProps = {
  readonly state: RingState;
  readonly size?: number;
  readonly tone?: Tone | undefined;
  readonly cools?: boolean;
  readonly draws?: boolean;
  readonly rests?: boolean;
};

export function StateRing({
  state,
  size = canvas,
  tone,
  cools = false,
  draws = false,
  rests = false,
}: StateRingProps) {
  const theme = useTheme();
  const isCalm = useReducedMotion();
  const isAwake = useAwake();
  const moves = isAwake && !isCalm;
  const { state: drawn, rest } = useDrawnState(state, { draws, moves });
  const isCool = rest === 'cool' || rest === 'still';
  const isQuiet = cools && isCool && drawn === 'done';
  const color = theme[tone ?? (isQuiet ? 'textMuted' : colors[drawn])].val;
  if (rest === 'still') return <StillRing size={size} color={color} mark={markOf(drawn)} />;
  return (
    <LivingRing
      size={size}
      color={color}
      state={drawn}
      turns={rest === 'none' && !isCalm}
      rests={rests && drawn === 'working'}
      isCool={isCool}
      isCalm={isCalm}
    />
  );
}
