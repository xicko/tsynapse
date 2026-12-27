import { useDirection } from '@tamagui/use-direction';
import { useState } from 'react';
import type { AccessibilityActionEvent, LayoutChangeEvent } from 'react-native';
import { GestureDetector } from 'react-native-gesture-handler';
import { useSharedValue } from 'react-native-reanimated';
import { scheduleOnRN } from 'react-native-worklets';
import { View } from 'tamagui';

import { FieldFrame, useFieldWords } from './field-frame';
import { readAsOne } from './pressable';
import { SliderThumb, SliderTrack, type SliderProps } from './slider-look';
import { between, shareAt, shareOf, target, valueAt } from './slider-scale';
import { useSettledShare } from './use-settled-share';
import { useSlideGesture } from './use-slide-gesture';

const steps = [{ name: 'increment' }, { name: 'decrement' }];

export function Slider({
  label,
  hint,
  error,
  labelShown = true,
  value,
  shown,
  least = 0,
  most = 100,
  step,
  disabled = false,
  testID,
  onSlide,
  onChoose,
}: SliderProps) {
  const words = { label, hint, error };
  const { noteId, said } = useFieldWords(words, { disabled });
  const isRightToLeft = useDirection() === 'rtl';
  const [held, setHeld] = useState<number>();
  const scale = { least, most, step };
  const width = useSharedValue(0);
  const share = useSettledShare(shareOf(value, scale), held !== undefined);
  const told = useSharedValue<number | undefined>(undefined);

  const hold = (wanted: number | undefined) => {
    setHeld(wanted);
    onSlide?.(wanted);
  };
  const choose = (wanted: number) => {
    hold(undefined);
    if (wanted !== value) onChoose(wanted);
  };
  const gesture = useSlideGesture({
    testID,
    disabled,
    onMove: (x) => {
      'worklet';
      const place = shareAt({ x, width: width.get(), isRightToLeft });
      const wanted = valueAt(place, scale);
      share.set(place);
      if (wanted === told.get()) return;
      told.set(wanted);
      scheduleOnRN(hold, wanted);
    },
    onEnd: (x) => {
      'worklet';
      told.set(undefined);
      const place = shareAt({ x, width: width.get(), isRightToLeft });
      scheduleOnRN(choose, valueAt(place, scale));
    },
    onCancel: () => {
      'worklet';
      told.set(undefined);
      scheduleOnRN(hold, undefined);
    },
  });

  return (
    <FieldFrame
      {...words}
      noteId={noteId}
      shown={shown}
      labelShown={labelShown}
      disabled={disabled}
    >
      <GestureDetector gesture={gesture}>
        <View
          {...readAsOne}
          {...said}
          role="slider"
          aria-valuemin={least}
          aria-valuemax={most}
          aria-valuenow={held ?? value}
          aria-valuetext={shown}
          accessibilityActions={disabled ? [] : steps}
          onAccessibilityAction={({ nativeEvent }: AccessibilityActionEvent) =>
            choose(
              between(value + (nativeEvent.actionName === 'increment' ? step : -step), least, most),
            )
          }
          height={target}
          justify="center"
          collapsable={false}
          onLayout={({ nativeEvent }: LayoutChangeEvent) => width.set(nativeEvent.layout.width)}
        >
          <SliderTrack to={share} width={width} />
          <SliderThumb at={share} width={width} />
        </View>
      </GestureDetector>
    </FieldFrame>
  );
}
