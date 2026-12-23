import { Settings } from '@tamagui/lucide-icons';
import { HeaderButton } from '@tsynapse/ui';
import { router, Tabs } from 'expo-router';

import { PageFrame } from '@/navigation/page-frame';
import { TabBar } from '@/navigation/tab-bar';
import { tabs } from '@/navigation/tabs';
import { headerOptions } from '@/theme/app-theme';

function SettingsButton() {
  return <HeaderButton label="Settings" icon={Settings} onPress={() => router.push('/settings')} />;
}

export default function TabsLayout() {
  return (
    <Tabs
      tabBar={(props) => <TabBar {...props} />}
      screenOptions={headerOptions}
      screenLayout={PageFrame}
    >
      {tabs.map(({ name, title }) => (
        <Tabs.Screen
          key={name}
          name={name}
          options={{
            title,
            headerLeft: name === 'devices' ? SettingsButton : undefined,
          }}
        />
      ))}
    </Tabs>
  );
}
