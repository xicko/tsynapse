import { useState } from 'react';
import { Platform, type AccessibilityActionEvent, type LayoutChangeEvent } from 'react-native';
import {
  GestureDetector,
  useExclusiveGestures,
  usePanGesture,
  useTapGesture,
} from 'react-native-gesture-handler';
import { View } from 'tamagui';

const thumb = 24;
const track = 6;
const reach = 44;
const sidewaysAfter = 4;
const upOrDownAfter = 10;
const largeStep = 2;

type SliderProps = {
  readonly label: string;
  readonly value: number;
  readonly shown: string;
  readonly least?: number;
  readonly most?: number;
  readonly step: number;
  readonly testID?: string;
  readonly onSlide?: (value: number | undefined) => void;
  readonly onChoose: (value: number) => void;
};

type Key = { readonly key: string; readonly preventDefault: () => void };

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
  const share = (now - least) / (most - least);

  const bounded = (wanted: number) => Math.min(most, Math.max(least, wanted));
  const valueAt = (x: number) => {
    const part = (x - thumb / 2) / Math.max(1, width - thumb);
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

  const wantedBy: Record<string, number> = {
    ArrowLeft: value - step,
    ArrowDown: value - step,
    ArrowRight: value + step,
    ArrowUp: value + step,
    PageDown: value - step * largeStep,
    PageUp: value + step * largeStep,
    Home: least,
    End: most,
  };
  const reachable: object =
    Platform.OS === 'web'
      ? {
          tabIndex: 0,
          onKeyDown: (event: Key) => {
            const wanted = wantedBy[event.key];
            if (wanted === undefined) return;
            event.preventDefault();
            choose(bounded(wanted));
          },
        }
      : {
          accessible: true,
          accessibilityActions: [{ name: 'increment' }, { name: 'decrement' }],
          onAccessibilityAction: ({ nativeEvent }: AccessibilityActionEvent) =>
            choose(bounded(value + (nativeEvent.actionName === 'increment' ? step : -step))),
        };

  return (
    <GestureDetector gesture={gesture} touchAction="pan-y">
      <View
        {...reachable}
        role="slider"
        aria-label={label}
        aria-valuemin={least}
        aria-valuemax={most}
        aria-valuenow={now}
        aria-valuetext={shown}
        height={reach}
        justify="center"
        rounded="$round"
        cursor="pointer"
        collapsable={false}
        onLayout={({ nativeEvent }: LayoutChangeEvent) => setWidth(nativeEvent.layout.width)}
        focusVisibleStyle={{
          outlineColor: '$outlineColor',
          outlineStyle: 'solid',
          outlineWidth: 2,
        }}
      >
        <View height={track} mx={thumb / 2} rounded="$round" bg="$borderStrong" overflow="hidden">
          <View height={track} width={`${share * 100}%`} bg="$accent" />
        </View>
        <View
          position="absolute"
          l={share * Math.max(0, width - thumb)}
          width={thumb}
          height={thumb}
          rounded="$round"
          bg="$accent"
          borderWidth={3}
          borderColor="$surface"
          opacity={width > 0 ? 1 : 0}
        />
      </View>
    </GestureDetector>
  );
}
