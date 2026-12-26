import type { ReactNode } from 'react';
import { SafeAreaInsetsContext, useSafeAreaInsets } from 'react-native-safe-area-context';

export function AboveSystemBar({ children }: { readonly children: ReactNode }) {
  const insets = useSafeAreaInsets();
  return <SafeAreaInsetsContext value={{ ...insets, bottom: 0 }}>{children}</SafeAreaInsetsContext>;
}
