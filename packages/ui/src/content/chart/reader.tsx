import type { AccessibilityActionEvent } from 'react-native';
import { GestureDetector, useExclusiveGestures, usePanGesture } from 'react-native-gesture-handler';
import { useSharedValue } from 'react-native-reanimated';
import { scheduleOnRN } from 'react-native-worklets';
import { View } from 'tamagui';

import { reachable } from '../../components/pressable';
import { stepTo } from '../shown/step-to';

import { nearest } from './points';
import type { ReaderProps } from './reader-props';

const sidewaysAfter = 4;
const upOrDownAfter = 10;
const heldFor = 200;

export function Reader({ label, said, places, index, height, onRead, children }: ReaderProps) {
  const last = useSharedValue(-1);
  const follow = (x: number) => {
    'worklet';
    const now = nearest(places, x);
    if (last.get() === now) return;
    last.set(now);
    scheduleOnRN(onRead, now);
  };
  const leave = () => {
    'worklet';
    last.set(-1);
    scheduleOnRN(onRead, undefined);
  };
  const sideways = usePanGesture({
    activeOffsetX: [-sidewaysAfter, sidewaysAfter],
    failOffsetY: [-upOrDownAfter, upOrDownAfter],
    onUpdate: ({ x }) => {
      'worklet';
      follow(x);
    },
    onDeactivate: leave,
  });
  const held = usePanGesture({
    activateAfterLongPress: heldFor,
    onActivate: ({ x }) => {
      'worklet';
      follow(x);
    },
    onUpdate: ({ x }) => {
      'worklet';
      follow(x);
    },
    onDeactivate: leave,
  });
  return (
    <GestureDetector gesture={useExclusiveGestures(sideways, held)}>
      <View
        {...reachable}
        role="slider"
        aria-label={label}
        aria-valuemin={0}
        aria-valuemax={Math.max(0, places.length - 1)}
        aria-valuenow={index}
        aria-valuetext={said}
        accessibilityActions={[{ name: 'increment' }, { name: 'decrement' }]}
        onAccessibilityAction={({ nativeEvent }: AccessibilityActionEvent) =>
          onRead(stepTo(nativeEvent.actionName, index, places.length - 1))
        }
        height={height}
        collapsable={false}
      >
        {children}
      </View>
    </GestureDetector>
  );
}
