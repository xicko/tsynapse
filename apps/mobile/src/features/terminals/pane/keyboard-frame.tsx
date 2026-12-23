import { useRef, useState, type ReactNode } from 'react';
import type { LayoutChangeEvent, View } from 'react-native';
import {
  KeyboardAvoidingView,
  KeyboardController,
  useKeyboardState,
} from 'react-native-keyboard-controller';

export function KeyboardFrame({ children }: { readonly children: ReactNode }) {
  const frame = useRef<View>(null);
  const [above, setAbove] = useState(0);

  const measure = ({ nativeEvent: { layout } }: LayoutChangeEvent) => {
    frame.current?.measureInWindow((_left, top) => setAbove(top - layout.y));
  };

  return (
    <KeyboardAvoidingView
      ref={frame}
      behavior="padding"
      keyboardVerticalOffset={above}
      style={{ flex: 1 }}
      onLayout={measure}
    >
      {children}
    </KeyboardAvoidingView>
  );
}

export function useKeyboardShown(): boolean {
  return useKeyboardState(({ isVisible }) => isVisible);
}

export function hideKeyboard() {
  void KeyboardController.dismiss();
}
