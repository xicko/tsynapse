import type { ReactNode } from 'react';
import {
  KeyboardAvoidingView,
  KeyboardController,
  useKeyboardState,
} from 'react-native-keyboard-controller';

export function KeyboardFrame({ children }: { readonly children: ReactNode }) {
  return (
    <KeyboardAvoidingView behavior="padding" automaticOffset style={{ flex: 1 }}>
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
