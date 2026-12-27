import { useLayoutEffect, useRef, useState, type ComponentRef, type RefObject } from 'react';
import { StyleSheet, View } from 'react-native';
import Animated, { css } from 'react-native-reanimated';
import { getFontSize, type GetProps } from 'tamagui';

import { Text } from '../components/text';
import { settleCurve } from '../theme/curves';
import { motion } from '../theme/motion';

import { wordsOf, type Roll, type Token } from './rolling-parts';

type TextProps = Omit<GetProps<typeof Text>, 'children'>;

export type RollingLook = {
  readonly text: TextProps;
  readonly looks: Readonly<Record<string, TextProps>> | undefined;
};

type Box = { readonly left: number; readonly top: number; readonly height: number };
type Place = { readonly getBoundingClientRect?: () => Box };
type Places = Map<string, Place>;
type RowRef = RefObject<ComponentRef<typeof View> | null>;
type Shift = { readonly x: number; readonly y: number } | 'other line';

const comesAfter = 50;
const seenShift = 0.5;
const widthOfSpace = 0.2688;

export const rollTakes = comesAfter + motion.relaxed + 20;
export const tabular = { fontVariant: ['tabular-nums'] } satisfies TextProps;

const shifted = (translateY: string) => ({ opacity: 0, transform: [{ translateY }] });
const inPlace = { opacity: 1, transform: [{ translateY: '0%' }] };

function rollOf(from: string, to: string) {
  const timing = { animationTimingFunction: settleCurve } as const;
  return {
    comes: {
      ...timing,
      animationName: css.keyframes({ from: shifted(from), to: inPlace }),
      animationDuration: motion.relaxed,
      animationDelay: comesAfter,
      animationFillMode: 'backwards',
    },
    goes: {
      ...timing,
      animationName: css.keyframes({ from: inPlace, to: shifted(to) }),
      animationDuration: motion.standard,
      animationFillMode: 'both',
    },
  } as const;
}

const rolls = { up: rollOf('70%', '-70%'), down: rollOf('-70%', '70%') };

const styles = StyleSheet.create({
  frame: { position: 'absolute', inset: 0 },
  clipped: { overflow: 'hidden' },
  row: { position: 'absolute', left: 0, right: 0, flexDirection: 'row', alignItems: 'baseline' },
  wraps: { flexWrap: 'wrap' },
  word: { flexDirection: 'row', alignItems: 'baseline', flexShrink: 1, minWidth: 0 },
  token: { flexShrink: 0 },
  lastToken: { flexShrink: 1, minWidth: 0 },
  unseen: { opacity: 0 },
});

function glideFrom({ x, y }: Exclude<Shift, string>) {
  return {
    animationName: {
      from: { transform: [{ translateX: x }, { translateY: y }] },
      to: { transform: [{ translateX: 0 }, { translateY: 0 }] },
    },
    animationDuration: motion.relaxed,
    animationTimingFunction: settleCurve,
    animationFillMode: 'backwards',
  } as const;
}

function boxOf(place: Place | undefined): Box {
  return place?.getBoundingClientRect?.() ?? { left: 0, top: 0, height: 0 };
}

function shiftsBetween(before: readonly Box[], after: readonly Box[], growth: number) {
  return after.map(({ left, top, height }, index): Shift => {
    const was = before[index];
    if (!was) return { x: 0, y: 0 };
    if (Math.abs(was.top - top) > height / 2) return 'other line';
    return { x: was.left - left, y: growth };
  });
}

function spaceIn({ fontSize }: TextProps): number {
  return widthOfSpace * getFontSize(fontSize as Parameters<typeof getFontSize>[0]);
}

type RowProps = RollingLook & {
  readonly tokens: readonly Token[];
  readonly wraps: boolean;
  readonly top: number;
  readonly row: RowRef;
  readonly places: RefObject<Places>;
  readonly motionOf: (token: Token) => object;
};

function TokenRow({ tokens, wraps, top, row, places, motionOf, text, looks }: RowProps) {
  const words = wraps ? wordsOf(tokens) : [tokens];
  return (
    <View
      ref={row}
      style={[styles.row, { top }, wraps ? [styles.wraps, { columnGap: spaceIn(text) }] : null]}
    >
      {words.map((word, at) => (
        <View key={at} style={styles.word}>
          {word.map((token, index) => (
            <View
              key={token.key}
              ref={(place) => {
                if (place) places.current.set(token.key, place);
                return () => void places.current.delete(token.key);
              }}
              style={index === word.length - 1 ? styles.lastToken : styles.token}
            >
              <Animated.View style={motionOf(token)}>
                <Text
                  {...text}
                  {...tabular}
                  {...(token.look ? looks?.[token.look] : {})}
                  numberOfLines={1}
                >
                  {token.text.replaceAll(' ', '\u00a0')}
                </Text>
              </Animated.View>
            </View>
          ))}
        </View>
      ))}
    </View>
  );
}

type RollingRowsProps = RollingLook & { readonly roll: Roll; readonly wraps: boolean };

export function RollingRows({ roll, wraps, ...look }: RollingRowsProps) {
  const { before, after, falls } = roll;
  const rowBefore = useRef<ComponentRef<typeof View>>(null);
  const rowAfter = useRef<ComponentRef<typeof View>>(null);
  const was = useRef<Places>(new Map());
  const is = useRef<Places>(new Map());
  const [moved, setMoved] = useState<{
    readonly growth: number;
    readonly shifts: readonly Shift[];
  }>({
    growth: 0,
    shifts: [],
  });
  const { comes, goes } = rolls[falls ? 'down' : 'up'];

  useLayoutEffect(() => {
    const stayed = (tokens: readonly Token[], places: Places) =>
      tokens.filter(({ stays }) => stays !== undefined).map(({ key }) => boxOf(places.get(key)));
    const [old, now] = [rowBefore.current ?? undefined, rowAfter.current ?? undefined].map(boxOf);
    const growth = wraps && old && now ? (now.height - old.height) / 2 : 0;
    const shifts = shiftsBetween(stayed(before, was.current), stayed(after, is.current), growth);
    setMoved({ growth, shifts });
  }, [before, after, wraps]);

  const shiftOf = ({ stays }: Token) => (stays === undefined ? undefined : moved.shifts[stays]);
  const leaves = (token: Token) =>
    token.stays === undefined || shiftOf(token) === 'other line' ? goes : styles.unseen;
  const arrives = (token: Token) => {
    const shift = shiftOf(token);
    if (token.stays === undefined || shift === 'other line') return comes;
    if (!shift || Math.abs(shift.x) + Math.abs(shift.y) < seenShift) return {};
    return glideFrom(shift);
  };
  const row = { wraps, ...look };
  return (
    <View aria-hidden pointerEvents="none" style={[styles.frame, wraps ? null : styles.clipped]}>
      <TokenRow
        {...row}
        tokens={before}
        top={moved.growth}
        row={rowBefore}
        places={was}
        motionOf={leaves}
      />
      <TokenRow {...row} tokens={after} top={0} row={rowAfter} places={is} motionOf={arrives} />
    </View>
  );
}
