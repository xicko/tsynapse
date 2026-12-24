import type { ReactNode } from 'react';
import { StyleSheet } from 'react-native';
import {
  KeyboardController,
  useKeyboardState,
  useReanimatedKeyboardAnimation,
  useWindowDimensions,
} from 'react-native-keyboard-controller';
import Animated, {
  measure,
  useAnimatedRef,
  useAnimatedStyle,
  useSharedValue,
} from 'react-native-reanimated';

import { coveredByKeyboard } from './covered-by-keyboard';

const styles = StyleSheet.create({ frame: { flex: 1 } });

type KeyboardFrameProps = { readonly mayHide?: number; readonly children: ReactNode };

export function KeyboardFrame({ mayHide = 0, children }: KeyboardFrameProps) {
  const frame = useAnimatedRef<Animated.View>();
  const { height: screen } = useWindowDimensions();
  const { height } = useReanimatedKeyboardAnimation();
  const layouts = useSharedValue(0);

  const lifted = useAnimatedStyle(() => {
    const keyboard = -height.get();
    const isDrawn = layouts.get() > 0;
    const place = isDrawn && keyboard > 0 ? measure(frame) : null;
    return { paddingBottom: coveredByKeyboard(place, keyboard, screen, mayHide) };
  });

  return (
    <Animated.View
      ref={frame}
      collapsable={false}
      onLayout={() => layouts.set((count) => count + 1)}
      style={[styles.frame, lifted]}
    >
      {children}
    </Animated.View>
  );
}

export function useKeyboardShown(): boolean {
  return useKeyboardState(({ isVisible }) => isVisible);
}

export function hideKeyboard() {
  void KeyboardController.dismiss();
}
