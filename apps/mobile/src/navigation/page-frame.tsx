import { useIsFocused } from 'expo-router';
import type { ReactElement } from 'react';
import { Platform, View } from 'react-native';

import { ConnectionLine } from '@/events/connection-line';

const shownPage = { flex: 1 };
const hiddenPage = Platform.OS === 'web' ? { flex: 1, visibility: 'hidden' as const } : shownPage;

export function PageFrame({ children }: { readonly children: ReactElement }) {
  return (
    <View style={useIsFocused() ? shownPage : hiddenPage}>
      <ConnectionLine />
      <View style={shownPage}>{children}</View>
    </View>
  );
}
