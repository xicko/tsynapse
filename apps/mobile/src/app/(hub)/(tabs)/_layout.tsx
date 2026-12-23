import { Settings } from '@tamagui/lucide-icons';
import { HeaderButton } from '@tsynapse/ui';
import { router, Tabs } from 'expo-router';
import { Platform } from 'react-native';

import { ConnectionIndicator } from '@/events/connection-indicator';
import { TabBar } from '@/navigation/tab-bar';
import { tabs } from '@/navigation/tabs';
import { headerOptions } from '@/theme/app-theme';

const shownScene = { flex: 1 };
const hiddenScene = Platform.OS === 'web' ? { flex: 1, visibility: 'hidden' } : shownScene;

type TabScreen = { readonly navigation: { readonly isFocused: () => boolean } };

function SettingsButton() {
  return <HeaderButton label="Settings" icon={Settings} onPress={() => router.push('/settings')} />;
}

export default function TabsLayout() {
  return (
    <Tabs
      tabBar={(props) => <TabBar {...props} />}
      screenOptions={({ navigation }: TabScreen) => ({
        ...headerOptions,
        sceneStyle: navigation.isFocused() ? shownScene : hiddenScene,
      })}
    >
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
