import { Settings } from '@tamagui/lucide-icons';
import { HeaderButton } from '@tsynapse/ui';
import { router, Tabs } from 'expo-router';
import { useReducedMotion } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { BottomBar } from '@/navigation/bottom-bar';
import { useConnectionTitle } from '@/navigation/connection-title';
import { useHasSidebar } from '@/navigation/layout-store';
import { inPageFrame } from '@/navigation/page-frame';
import { tabs } from '@/navigation/tabs';
import { useTitlePlace } from '@/navigation/use-title-place';
import { headerOptions } from '@/theme/app-theme';

function SettingsButton() {
  return <HeaderButton label="Settings" icon={Settings} onPress={() => router.push('/settings')} />;
}

export default function TabsLayout() {
  const { bottom } = useSafeAreaInsets();
  const wide = useHasSidebar();
  const isCalm = useReducedMotion();
  const titlePlace = useTitlePlace();
  const connectionTitle = useConnectionTitle();
  return (
    <Tabs
      tabBar={(props) => <BottomBar {...props} />}
      screenOptions={{
        ...headerOptions,
        ...titlePlace,
        ...connectionTitle,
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
