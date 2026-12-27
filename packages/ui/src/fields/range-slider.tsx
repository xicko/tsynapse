import { t } from '@lingui/core/macro';
import { useDirection } from '@tamagui/use-direction';
import { useState } from 'react';
import { Platform, type AccessibilityActionEvent, type LayoutChangeEvent } from 'react-native';
import { GestureDetector } from 'react-native-gesture-handler';
import { useSharedValue, type SharedValue } from 'react-native-reanimated';
import { scheduleOnRN } from 'react-native-worklets';
import { View } from 'tamagui';

import { FieldFrame, useFieldWords, type FieldWords } from '../components/field-frame';
import { readAsOne } from '../components/pressable';
import { SliderThumb, SliderTrack, ThumbLook } from '../components/slider-look';
import {
  shareAt,
  shareOf,
  target,
  thumbSize,
  valueAt,
  type SliderScale,
} from '../components/slider-scale';
import { useSettledShare } from '../components/use-settled-share';
import { useSlideGesture } from '../components/use-slide-gesture';
import { focusRing } from '../theme/focus-ring';

import { endNear, moved, wantedByKey, type Span, type SpanEnd } from './parts/span';

type RangeSliderProps = FieldWords & {
  readonly value: Span;
  readonly inWords?: (value: number) => string;
  readonly least?: number;
  readonly most?: number;
  readonly step: number;
  readonly disabled?: boolean;
  readonly testID?: string;
  readonly onChoose: (value: Span) => void;
};

const steps = [{ name: 'increment' }, { name: 'decrement' }];
const around = { m: (thumbSize - target) / 2 };

type EndProps = {
  readonly end: SpanEnd;
  readonly at: SharedValue<number>;
  readonly width: SharedValue<number>;
  readonly now: Span;
  readonly scale: SliderScale;
  readonly inWords: (value: number) => string;
  readonly said: ReturnType<typeof useFieldWords>['said'];
  readonly disabled: boolean;
  readonly isRightToLeft: boolean;
  readonly onMove: (end: SpanEnd, wanted: number) => void;
};

function End({
  end,
  at,
  width,
  now,
  scale,
  inWords,
  said,
  disabled,
  isRightToLeft,
  onMove,
}: EndProps) {
  const own = now[end];
  const name = said['aria-label'];
  const keys = {
    tabIndex: disabled ? -1 : 0,
    onKeyDown: (event: KeyboardEvent) => {
      const wanted = wantedByKey(event.key, own, scale, isRightToLeft);
      if (wanted === undefined || disabled) return;
      event.preventDefault();
      onMove(end, wanted);
    },
  } as object;
  const actions = {
    accessibilityActions: disabled ? [] : steps,
    onAccessibilityAction: ({ nativeEvent }: AccessibilityActionEvent) =>
      onMove(end, own + (nativeEvent.actionName === 'increment' ? scale.step : -scale.step)),
  } as object;
  return (
    <SliderThumb at={at} width={width}>
      <View
        {...readAsOne}
        {...said}
        id={end === 0 ? said.id : `${said.id}-${end}`}
        {...(Platform.OS === 'web' ? keys : actions)}
        {...around}
        role="slider"
        aria-label={end === 0 ? t`${name}, from` : t`${name}, to`}
        aria-valuemin={end === 0 ? scale.least : now[0]}
        aria-valuemax={end === 0 ? now[1] : scale.most}
        aria-valuenow={own}
        aria-valuetext={inWords(own)}
        width={target}
        height={target}
        items="center"
        justify="center"
        rounded="$round"
        focusVisibleStyle={focusRing}
      >
        <ThumbLook />
      </View>
    </SliderThumb>
  );
}

export function RangeSlider({
  label,
  hint,
  error,
  value,
  inWords = String,
  least = 0,
  most = 100,
  step,
  disabled = false,
  testID,
  onChoose,
}: RangeSliderProps) {
  const words = { label, hint, error };
  const { noteId, said } = useFieldWords(words, { disabled });
  const isRightToLeft = useDirection() === 'rtl';
  const [held, setHeld] = useState<Span>();
  const [from, to] = value;
  const scale = { least, most, step };
  const now = held ?? value;
  const lower = inWords(now[0]);
  const upper = inWords(now[1]);
  const width = useSharedValue(0);
  const first = useSettledShare(shareOf(from, scale), held !== undefined);
  const last = useSettledShare(shareOf(to, scale), held !== undefined);
  const holding = useSharedValue<SpanEnd | undefined>(undefined);
  const told = useSharedValue<number | undefined>(undefined);

  const choose = (next: Span) => {
    setHeld(undefined);
    if (next[0] !== from || next[1] !== to) onChoose(next);
  };
  const endAt = (wanted: number) => {
    'worklet';
    const end = holding.get() ?? endNear(wanted, [from, to]);
    holding.set(end);
    return end;
  };
  const letGo = () => {
    'worklet';
    holding.set(undefined);
    told.set(undefined);
  };
  const gesture = useSlideGesture({
    testID,
    disabled,
    onMove: (x) => {
      'worklet';
      const share = shareAt({ x, width: width.get(), isRightToLeft });
      const wanted = valueAt(share, scale);
      const end = endAt(wanted);
      if (end === 0) first.set(Math.min(share, shareOf(to, scale)));
      if (end === 1) last.set(Math.max(share, shareOf(from, scale)));
      if (end === undefined || wanted === told.get()) return;
      told.set(wanted);
      scheduleOnRN(setHeld, moved([from, to], end, wanted, scale));
    },
    onEnd: (x) => {
      'worklet';
      const wanted = valueAt(shareAt({ x, width: width.get(), isRightToLeft }), scale);
      const end = endAt(wanted);
      letGo();
      scheduleOnRN(choose, end === undefined ? [from, to] : moved([from, to], end, wanted, scale));
    },
    onCancel: () => {
      'worklet';
      letGo();
      scheduleOnRN(setHeld, undefined);
    },
  });
  const ends = {
    now,
    scale,
    inWords,
    said,
    disabled,
    isRightToLeft,
    width,
    onMove: (end: SpanEnd, wanted: number) => choose(moved(value, end, wanted, scale)),
  };

  return (
    <FieldFrame {...words} noteId={noteId} shown={t`${lower} to ${upper}`} disabled={disabled}>
      <GestureDetector gesture={gesture} touchAction="pan-y">
        <View
          role="group"
          testID={testID ? `${testID}-track` : undefined}
          aria-label={label}
          height={target}
          justify="center"
          collapsable={false}
          onLayout={({ nativeEvent }: LayoutChangeEvent) => width.set(nativeEvent.layout.width)}
        >
          <SliderTrack from={first} to={last} width={width} />
          <End end={0} at={first} {...ends} />
          <End end={1} at={last} {...ends} />
        </View>
      </GestureDetector>
    </FieldFrame>
  );
}
