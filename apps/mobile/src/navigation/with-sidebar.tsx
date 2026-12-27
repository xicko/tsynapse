import { usePathname } from 'expo-router';
import { useEffect, useState, type ReactNode } from 'react';
import { SafeAreaInsetsContext, useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, XStack } from 'tamagui';

import { rememberTab } from './last-tab';
import { useHasSidebar } from './layout-store';
import { beginOpening, followOpening } from './opening';
import { Sidebar } from './sidebar';

export function WithSidebar({ children }: { readonly children: ReactNode }) {
  const pathname = usePathname();
  const insets = useSafeAreaInsets();
  const wide = useHasSidebar();

  useState(beginOpening);
  useEffect(() => {
    rememberTab(pathname);
    return followOpening();
  }, [pathname]);

  return (
    <SafeAreaInsetsContext value={wide ? { ...insets, left: 0 } : insets}>
      <XStack flex={1}>
        <Sidebar shown={wide} />
        <View flex={1} minW={0}>
          {children}
        </View>
      </XStack>
    </SafeAreaInsetsContext>
  );
}
