import { useRef, useState, type ReactNode } from 'react';
import { View, type HostInstance } from 'react-native';
import {
  KeyboardAvoidingView,
  KeyboardController,
  useKeyboardState,
} from 'react-native-keyboard-controller';

export function KeyboardFrame({ children }: { readonly children: ReactNode }) {
  const frame = useRef<HostInstance>(null);
  const [above, setAbove] = useState(0);

  const measure = () => {
    frame.current?.measureInWindow((_left, top) => setAbove(top));
  };

  return (
    <View ref={frame} style={{ flex: 1 }} onLayout={measure}>
      <KeyboardAvoidingView behavior="padding" keyboardVerticalOffset={above} style={{ flex: 1 }}>
        {children}
      </KeyboardAvoidingView>
    </View>
  );
}

export function useKeyboardShown(): boolean {
  return useKeyboardState(({ isVisible }) => isVisible);
}

export function hideKeyboard() {
  void KeyboardController.dismiss();
}
