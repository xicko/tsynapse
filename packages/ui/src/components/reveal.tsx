import {
  createContext,
  use,
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type ReactNode,
} from 'react';
import { Platform, View, type LayoutChangeEvent } from 'react-native';
import Animated, { useReducedMotion } from 'react-native-reanimated';
import { getTokenValue } from 'tamagui';

import { scale } from '../theme/scale';
import { useUnseen } from '../motion/unseen';
import { settleCurve } from '../theme/curves';
import { motion } from '../theme/motion';

const fadeIn = { from: { opacity: 0 } };

type RevealProps = {
  readonly open: boolean;
  readonly appears?: boolean;
  readonly follows?: boolean;
  readonly keeps?: 'top' | 'bottom';
  readonly inGap?: Parameters<typeof getTokenValue>[0];
  readonly children: ReactNode;
};

const twoFrames = 60;
const focusRing = Platform.OS === 'web' ? scale.space[1] : 0;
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

const InsideMoves = createContext<() => void>(() => undefined);

function afterTwoFrames(then: () => void): () => void {
  let frame = requestAnimationFrame(() => {
    frame = requestAnimationFrame(then);
  });
  return () => cancelAnimationFrame(frame);
}

function useOpening(open: boolean, openAtFirst: boolean, duration: number) {
  const wasOpen = useRef(openAtFirst);
  const isOpening = useRef(open && !openAtFirst);

  useEffect(() => {
    const opens = open && !wasOpen.current;
    wasOpen.current = open;
    if (!opens) return undefined;
    isOpening.current = true;
    const timer = setTimeout(
      () => {
        isOpening.current = false;
      },
      duration + 2 * twoFrames,
    );
    return () => {
      clearTimeout(timer);
      isOpening.current = false;
    };
  }, [open, duration]);

  return isOpening;
}

type FollowingOptions = {
  readonly isOpening: { readonly current: boolean };
  readonly duration: number;
  readonly onSettled: () => void;
};

function useFollowing({ isOpening, duration, onSettled }: FollowingOptions) {
  const tellAround = use(InsideMoves);
  const cancel = useRef<() => void>(undefined);
  const isMoving = useRef(false);
  const [following, setFollowing] = useState(false);

  useEffect(() => () => cancel.current?.(), []);

  const follow = useCallback(() => {
    tellAround();
    if (isOpening.current) return;
    cancel.current?.();
    isMoving.current = true;
    setFollowing(true);
    const settle = () => {
      isMoving.current = false;
      onSettled();
      setFollowing(false);
    };
    const timer = setTimeout(() => {
      cancel.current = afterTwoFrames(settle);
    }, duration + twoFrames);
    cancel.current = () => clearTimeout(timer);
  }, [tellAround, isOpening, duration, onSettled]);

  return { following, isMoving, follow, tellAround };
}

type FoldHeightOptions = {
  readonly open: boolean;
  readonly openAtFirst: boolean;
  readonly isFree: boolean;
  readonly duration: number;
};

function useFoldHeight({ open, openAtFirst, isFree, duration }: FoldHeightOptions) {
  const last = useRef(0);
  const [free, setFree] = useState(isFree);
  const [measured, setMeasured] = useState<number>();
  const settle = useCallback(() => setMeasured(last.current), []);
  const { following, isMoving, follow, tellAround } = useFollowing({
    isOpening: useOpening(open, openAtFirst, duration),
    duration,
    onSettled: settle,
  });

  useLayoutEffect(() => {
    if (!open) tellAround();
  }, [open, tellAround]);

  useEffect(() => {
    if (open || !free) return undefined;
    let frame = requestAnimationFrame(() => {
      setMeasured(last.current);
      frame = requestAnimationFrame(() => setFree(false));
    });
    return () => cancelAnimationFrame(frame);
  }, [open, free]);

  const measure = ({ nativeEvent }: LayoutChangeEvent) => {
    const { height } = nativeEvent.layout;
    last.current = height;
    if (free || isMoving.current) return;
    if (measured === undefined ? !openAtFirst : measured !== height) tellAround();
    setMeasured(height);
  };

  const unmeasured = openAtFirst ? undefined : 0;
  const natural = free || following ? undefined : (measured ?? unmeasured);
  return { height: open ? natural : free ? measured : 0, measure, follow };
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
  const { height, measure, follow } = useFoldHeight({
    open,
    openAtFirst,
    isFree: openAtFirst && !follows,
    duration,
  });
  const out = open && height !== 0;
  const gap = Number(getTokenValue(inGap, 'space'));
  return (
    <Animated.View
      aria-hidden={!open}
      pointerEvents="box-none"
      style={{
        overflow: height === undefined ? 'hidden' : letsContentKeepItsHeight,
        justifyContent: keeps === 'bottom' ? 'flex-end' : 'flex-start',
        height: height === undefined ? undefined : height + 2 * focusRing,
        padding: focusRing,
        margin: -focusRing,
        marginTop: (out ? 0 : -gap) - focusRing,
        opacity: out ? 1 : 0,
        transitionProperty: ['height', 'opacity', 'marginTop'],
        transitionDuration: duration,
        transitionTimingFunction: settleCurve,
      }}
    >
      <View onLayout={measure}>
        <InsideMoves value={follow}>{children}</InsideMoves>
      </View>
    </Animated.View>
  );
}

type AppearingProps = Pick<RevealProps, 'open' | 'appears' | 'children'>;

function Appearing({ open, appears = false, children }: AppearingProps) {
  const isCalm = useReducedMotion();
  const [openAtFirst, setOpenAtFirst] = useState(open && !appears);
  if (!open) {
    if (openAtFirst) setOpenAtFirst(false);
    return null;
  }
  const fades = !openAtFirst && !isCalm;
  return (
    <Animated.View
      pointerEvents="box-none"
      style={
        fades && {
          animationName: fadeIn,
          animationDuration: motion.standard,
          animationTimingFunction: settleCurve,
        }
      }
    >
      {children}
    </Animated.View>
  );
}

function Folding(props: RevealProps) {
  const isCalm = useReducedMotion();
  const duration = useUnseen() || isCalm ? 0 : motion.standard;
  const shown = useLastShown(props.open, props.children, duration && duration + twoFrames);
  const [openAtFirst, setOpenAtFirst] = useState(props.open && !props.appears);
  if (!props.open && shown === null) {
    if (openAtFirst) setOpenAtFirst(false);
    return null;
  }
  return (
    <Fold {...props} openAtFirst={openAtFirst} duration={duration}>
      {shown}
    </Fold>
  );
}

export const HeightsAtOnce = createContext(false);

export function Reveal(props: RevealProps) {
  return use(HeightsAtOnce) ? <Appearing {...props} /> : <Folding {...props} />;
}

export function SmoothHeight({ keeps = 'top', children }: Pick<RevealProps, 'keeps' | 'children'>) {
  return (
    <Reveal open follows keeps={keeps}>
      {children}
    </Reveal>
  );
}
