import { Settings } from '@tamagui/lucide-icons';
import { HeaderButton } from '@tsynapse/ui';
import { router, Tabs, useIsFocused } from 'expo-router';
import type { ReactElement } from 'react';
import { Platform, View } from 'react-native';

import { ConnectionIndicator } from '@/events/connection-indicator';
import { TabBar } from '@/navigation/tab-bar';
import { tabs } from '@/navigation/tabs';
import { headerOptions } from '@/theme/app-theme';

const shownPage = { flex: 1 };
const hiddenPage = { flex: 1, visibility: 'hidden' as const };

function WebPage({ children }: { readonly children: ReactElement }) {
  return <View style={useIsFocused() ? shownPage : hiddenPage}>{children}</View>;
}

const pageLayout = Platform.OS === 'web' ? { screenLayout: WebPage } : {};

function SettingsButton() {
  return <HeaderButton label="Settings" icon={Settings} onPress={() => router.push('/settings')} />;
}

export default function TabsLayout() {
  return (
    <Tabs tabBar={(props) => <TabBar {...props} />} screenOptions={headerOptions} {...pageLayout}>
      {tabs.map(({ name, title }) => (
        <Tabs.Screen
          key={name}
          name={name}
          options={{
            title,
            headerLeft: name === 'devices' ? SettingsButton : undefined,
            headerRight: name === 'devices' ? ConnectionIndicator : undefined,
          }}
        />
      ))}
    </Tabs>
  );
}
