import { useState } from 'react';
import type { AccessibilityActionEvent, LayoutChangeEvent } from 'react-native';
import {
  GestureDetector,
  useExclusiveGestures,
  usePanGesture,
  useTapGesture,
} from 'react-native-gesture-handler';
import { View } from 'tamagui';

import { SliderLook, thumbSize, type SliderProps } from './slider-look';

const sidewaysAfter = 4;
const upOrDownAfter = 10;
const reachable = { accessible: true };

export function Slider({
  label,
  value,
  shown,
  least = 0,
  most = 100,
  step,
  testID,
  onSlide,
  onChoose,
}: SliderProps) {
  const [width, setWidth] = useState(0);
  const [held, setHeld] = useState<number>();
  const now = held ?? value;

  const bounded = (wanted: number) => Math.min(most, Math.max(least, wanted));
  const valueAt = (x: number) => {
    const part = (x - thumbSize / 2) / Math.max(1, width - thumbSize);
    return bounded(least + Math.round((part * (most - least)) / step) * step);
  };
  const hold = (wanted: number | undefined) => {
    setHeld(wanted);
    onSlide?.(wanted);
  };
  const choose = (wanted: number) => {
    hold(undefined);
    if (wanted !== value) onChoose(wanted);
  };

  const pan = usePanGesture({
    disableReanimated: true,
    testID,
    activeOffsetX: [-sidewaysAfter, sidewaysAfter],
    failOffsetY: [-upOrDownAfter, upOrDownAfter],
    onUpdate: ({ x }) => hold(valueAt(x)),
    onDeactivate: ({ x, canceled }) => {
      if (canceled) hold(undefined);
      else choose(valueAt(x));
    },
  });
  const tap = useTapGesture({
    disableReanimated: true,
    onActivate: ({ x }) => choose(valueAt(x)),
  });
  const gesture = useExclusiveGestures(pan, tap);

  return (
    <GestureDetector gesture={gesture}>
      <View
        {...reachable}
        role="slider"
        aria-label={label}
        aria-valuemin={least}
        aria-valuemax={most}
        aria-valuenow={now}
        aria-valuetext={shown}
        accessibilityActions={[{ name: 'increment' }, { name: 'decrement' }]}
        onAccessibilityAction={({ nativeEvent }: AccessibilityActionEvent) =>
          choose(bounded(value + (nativeEvent.actionName === 'increment' ? step : -step)))
        }
        height={44}
        justify="center"
        collapsable={false}
        onLayout={({ nativeEvent }: LayoutChangeEvent) => setWidth(nativeEvent.layout.width)}
      >
        <SliderLook share={(now - least) / (most - least)} />
      </View>
    </GestureDetector>
  );
}
