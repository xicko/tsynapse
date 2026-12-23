import { useEffect, useRef, useState, type ReactNode } from 'react';
import { Platform, View, type LayoutChangeEvent } from 'react-native';
import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';
import { getTokenValue } from 'tamagui';

import { motion, settle } from '../theme/motion';

const curve = cubicBezier(...settle);

type RevealProps = {
  readonly open: boolean;
  readonly appears?: boolean;
  readonly follows?: boolean;
  readonly keeps?: 'top' | 'bottom';
  readonly inGap?: Parameters<typeof getTokenValue>[0];
  readonly children: ReactNode;
};

const twoFrames = 60;
const letsContentKeepItsHeight = Platform.OS === 'web' ? 'hidden' : 'scroll';

function useLastShown(open: boolean, children: ReactNode, leavesFor: number) {
  const [last, setLast] = useState<ReactNode>(open ? children : null);
  if (open && last !== children) setLast(children);

  useEffect(() => {
    if (open) return undefined;
    const timer = setTimeout(() => setLast(null), leavesFor);
    return () => clearTimeout(timer);
  }, [open, leavesFor]);

  return open ? children : leavesFor === 0 ? null : last;
}

type FoldProps = RevealProps & { readonly openAtFirst: boolean; readonly duration: number };

function useFoldHeight(open: boolean, isFree: boolean) {
  const last = useRef(0);
  const [free, setFree] = useState(isFree);
  const [measured, setMeasured] = useState<number>();

  useEffect(() => {
    if (open || !free) return undefined;
    let frame = requestAnimationFrame(() => {
      setMeasured(last.current);
      frame = requestAnimationFrame(() => setFree(false));
    });
    return () => cancelAnimationFrame(frame);
  }, [open, free]);

  const measure = ({ nativeEvent }: LayoutChangeEvent) => {
    last.current = nativeEvent.layout.height;
    if (!free) setMeasured(last.current);
  };
  return { free, measured, measure };
}

function Fold({
  open,
  openAtFirst,
  duration,
  follows = false,
  keeps = 'top',
  inGap = '$0',
  children,
}: FoldProps) {
  const { free, measured, measure } = useFoldHeight(open, openAtFirst && !follows);
  const natural = free ? undefined : (measured ?? (openAtFirst ? undefined : 0));
  const out = open && natural !== 0;
  const height = open ? natural : free ? measured : 0;
  const gap = Number(getTokenValue(inGap, 'space'));
  return (
    <Animated.View
      aria-hidden={!open}
      style={{
        overflow: height === undefined ? 'hidden' : letsContentKeepItsHeight,
        justifyContent: keeps === 'bottom' ? 'flex-end' : 'flex-start',
        height,
        marginTop: out ? 0 : -gap,
        opacity: out ? 1 : 0,
        transitionProperty: ['height', 'opacity', 'marginTop'],
        transitionDuration: duration,
        transitionTimingFunction: curve,
      }}
    >
      <View onLayout={measure}>{children}</View>
    </Animated.View>
  );
}

export function Reveal(props: RevealProps) {
  const duration = useReducedMotion() ? 0 : motion.standard;
  const shown = useLastShown(props.open, props.children, duration && duration + twoFrames);
  const [openAtFirst] = useState(props.open && !props.appears);
  if (!props.open && shown === null) return null;
  return (
    <Fold {...props} openAtFirst={openAtFirst} duration={duration}>
      {shown}
    </Fold>
  );
}

export function SmoothHeight({ keeps = 'top', children }: Pick<RevealProps, 'keeps' | 'children'>) {
  return (
    <Reveal open follows keeps={keeps}>
      {children}
    </Reveal>
  );
}
