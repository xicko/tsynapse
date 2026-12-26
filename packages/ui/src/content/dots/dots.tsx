import { useState } from 'react';
import type { AccessibilityActionEvent } from 'react-native';
import { GestureDetector, useTapGesture } from 'react-native-gesture-handler';
import { scheduleOnRN } from 'react-native-worklets';
import { View } from 'tamagui';

import { reachable } from '../../components/pressable';
import { stepTo } from '../shown/step-to';

import type { DotsProps } from './dots-props';

export function Dots({ label, said, index, count, isMirrored, onChoose, children }: DotsProps) {
  const [width, setWidth] = useState(0);
  const step = (name: string) => onChoose(stepTo(name, index, count - 1) ?? index);
  const tap = useTapGesture({
    onActivate: ({ x }) => {
      'worklet';
      scheduleOnRN(step, x > width / 2 === isMirrored ? 'decrement' : 'increment');
    },
  });
  return (
    <GestureDetector gesture={tap}>
      <View
        {...reachable}
        role="slider"
        aria-label={label}
        aria-valuemin={1}
        aria-valuemax={count}
        aria-valuenow={index + 1}
        aria-valuetext={said}
        accessibilityActions={[{ name: 'increment' }, { name: 'decrement' }]}
        onAccessibilityAction={({ nativeEvent }: AccessibilityActionEvent) =>
          step(nativeEvent.actionName)
        }
        collapsable={false}
        onLayout={({ nativeEvent }) => setWidth(nativeEvent.layout.width)}
      >
        {children}
      </View>
    </GestureDetector>
  );
}
