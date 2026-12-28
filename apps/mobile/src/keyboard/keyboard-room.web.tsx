import type { ReactNode } from 'react';
import { ScrollView, type ScrollViewProps } from 'react-native';

type ScrollAboveKeyboardProps = ScrollViewProps & { readonly bottomOffset?: number };

export function ScrollAboveKeyboard({ bottomOffset: _, ...props }: ScrollAboveKeyboardProps) {
  return <ScrollView {...props} />;
}

export function KeyboardProvider({ children }: { readonly children: ReactNode }) {
  return children;
}
