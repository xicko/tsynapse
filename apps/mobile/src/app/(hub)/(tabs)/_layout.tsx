import { Settings } from '@tamagui/lucide-icons';
import { HeaderButton } from '@tsynapse/ui';
import { router, Tabs } from 'expo-router';
import { useReducedMotion } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { useHasSidebar } from '@/navigation/layout-store';
import { inPageFrame } from '@/navigation/page-frame';
import { TabBar } from '@/navigation/tab-bar';
import { tabs } from '@/navigation/tabs';
import { headerOptions } from '@/theme/app-theme';

function SettingsButton() {
  return <HeaderButton label="Settings" icon={Settings} onPress={() => router.push('/settings')} />;
}

export default function TabsLayout() {
  const { bottom } = useSafeAreaInsets();
  const wide = useHasSidebar();
  const isCalm = useReducedMotion();
  return (
    <Tabs
      tabBar={(props) => (wide ? null : <TabBar {...props} />)}
      screenOptions={{
        ...headerOptions,
        headerTitleAlign: wide ? 'left' : 'center',
        animation: isCalm ? 'none' : 'fade',
        sceneStyle: { paddingBottom: wide ? bottom : 0 },
      }}
      screenLayout={inPageFrame}
    >
      {tabs.map(({ name, title }) => (
        <Tabs.Screen
          key={name}
          name={name}
          options={{
            title,
            headerLeft: name === 'devices' && !wide ? SettingsButton : undefined,
          }}
        />
      ))}
    </Tabs>
  );
}
