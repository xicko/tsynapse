import { useIsFocused } from 'expo-router';
import type { ReactElement } from 'react';
import { Platform, View } from 'react-native';

import { ConnectionLine } from '@/events/connection-line';
import { RequestLine } from '@/features/agents/approvals/request-line';
import { NewPageLine } from '@/page/new-page-line';

const shownPage = { flex: 1 };
const hiddenPage = Platform.OS === 'web' ? { flex: 1, visibility: 'hidden' as const } : shownPage;

export function PageFrame({ children }: { readonly children: ReactElement }) {
  const focused = useIsFocused();
  return (
    <View style={focused ? shownPage : hiddenPage}>
      <ConnectionLine />
      <NewPageLine />
      {focused ? <RequestLine /> : null}
      <View style={shownPage}>{children}</View>
    </View>
  );
}
