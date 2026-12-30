import { Tabs } from 'expo-router';
import { useReducedMotion } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { backOrder } from '@/navigation/back-order';
import { BottomBar } from '@/navigation/bottom-bar';
import { useConnectionTitle } from '@/navigation/connection-title';
import { useHasSidebar } from '@/navigation/layout-store';
import { inPageFrame } from '@/navigation/page-frame';
import { SettingsButton } from '@/navigation/settings-button';
import { tabs } from '@/navigation/tabs';
import { useTabScenes } from '@/navigation/use-tab-scenes';
import { useTitlePlace } from '@/navigation/use-title-place';
import { headerOptions } from '@/theme/app-theme';

export default function TabsLayout() {
  const { bottom } = useSafeAreaInsets();
  const wide = useHasSidebar();
  const isCalm = useReducedMotion();
  const titlePlace = useTitlePlace();
  const connectionTitle = useConnectionTitle();
  const { hearTabs, sceneOf } = useTabScenes();
  return (
    <Tabs
      backBehavior={backOrder}
      tabBar={(props) => <BottomBar {...props} />}
      screenListeners={hearTabs}
      screenOptions={(tab) => ({
        ...headerOptions,
        ...titlePlace,
        ...connectionTitle,
        headerLeft: wide ? undefined : () => <SettingsButton />,
        animation: isCalm ? 'none' : 'fade',
        sceneStyle: sceneOf(tab, wide ? bottom : 0),
      })}
      screenLayout={inPageFrame}
    >
      {tabs.map(({ name, title }) => (
        <Tabs.Screen key={name} name={name} options={{ title, headerShown: name !== 'agents' }} />
      ))}
    </Tabs>
  );
}
