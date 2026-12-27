import { useDirection } from '@tamagui/use-direction';
import type { ReactNode } from 'react';
import { StyleSheet } from 'react-native';
import Animated, { useAnimatedStyle, type SharedValue } from 'react-native-reanimated';
import { View } from 'tamagui';

import { scale } from '../theme/scale';
export const thumbSize = scale.size[5];
const trackHeight = scale.size['1.5'];

const trackHeight = scale.size[1.5];

export type SliderProps = FieldWords & {
  readonly value: number;
  readonly shown: string;
  readonly least?: number;
  readonly most?: number;
  readonly step: number;
  readonly labelShown?: boolean;
  readonly disabled?: boolean;
  readonly testID?: string;
  readonly onSlide?: (value: number | undefined) => void;
  readonly onChoose: (value: number) => void;
};

type TrackProps = {
  readonly from?: SharedValue<number>;
  readonly to: SharedValue<number>;
  readonly width: SharedValue<number>;
};

export function SliderTrack({ from, to, width }: TrackProps) {
  const isRightToLeft = useDirection() === 'rtl';
  const filled = useAnimatedStyle(() => {
    const start = from?.get() ?? 0;
    const length = Math.max(0, width.get() - thumbSize);
    return {
      transform: [
        { translateX: start * length * (isRightToLeft ? -1 : 1) },
        { scaleX: to.get() - start },
      ],
    };
  });
  return (
    <View
      height={trackHeight}
      mx={thumbSize / 2}
      rounded="$round"
      bg="$borderStrong"
      overflow="hidden"
      pointerEvents="none"
    >
      <Animated.View
        style={[styles.filled, isRightToLeft ? styles.fromTheRight : styles.fromTheLeft, filled]}
      >
        <View height={trackHeight} width={`${share * 100}%`} bg="$accent" />
      </View>
      <View position="absolute" l={0} r={thumbSize} pointerEvents="none">
        <View
          l={`${share * 100}%`}
          width={thumbSize}
          height={thumbSize}
          rounded="$round"
          bg="$accent"
          borderWidth="$line.strong"
          borderColor="$surface"
        />
      </View>
    </>
  );
}

type SliderThumbProps = {
  readonly at: SharedValue<number>;
  readonly width: SharedValue<number>;
  readonly children?: ReactNode;
};

export function SliderThumb({ at, width, children }: SliderThumbProps) {
  const isRightToLeft = useDirection() === 'rtl';
  const moved = useAnimatedStyle(() => {
    const length = Math.max(0, width.get() - thumbSize);
    return {
      opacity: width.get() > 0 ? 1 : 0,
      transform: [{ translateX: at.get() * length * (isRightToLeft ? -1 : 1) }],
    };
  });
  return (
    <View position="absolute" start={0}>
      <Animated.View style={moved}>{children ?? <ThumbLook />}</Animated.View>
    </View>
  );
}

export function ThumbLook() {
  return (
    <View
      width={thumbSize}
      height={thumbSize}
      rounded="$round"
      bg="$accent"
      borderWidth={3}
      borderColor="$surface"
      pointerEvents="none"
    />
  );
}

const styles = StyleSheet.create({
  filled: { height: trackHeight },
  fromTheLeft: { transformOrigin: 'left' },
  fromTheRight: { transformOrigin: 'right' },
});
