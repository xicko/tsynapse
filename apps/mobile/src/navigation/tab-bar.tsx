import type { Tabs } from 'expo-router';
import type { ComponentProps } from 'react';
import { ScrollView } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { useTheme, XStack } from 'tamagui';

import { useWaitingApprovals } from '@/features/agents/approvals/approval-queries';

import { TabItem } from './tab-item';
import { tabs } from './tabs';

type TabBarProps = Parameters<NonNullable<ComponentProps<typeof Tabs>['tabBar']>>[0];

export function TabBar({ state, navigation }: TabBarProps) {
  const theme = useTheme();
  const insets = useSafeAreaInsets();
  const waiting = useWaitingApprovals().data?.length;
  const activeName = state.routes[state.index]?.name;

  const open = (name: string) => {
    const route = state.routes.find((candidate) => candidate.name === name);
    if (!route) return;
    const event = navigation.emit({
      type: 'tabPress',
      target: route.key,
      canPreventDefault: true,
    });
    if (name !== activeName && !event.defaultPrevented) navigation.navigate(name, route.params);
  };

  return (
    <ScrollView
      horizontal
      role="tablist"
      showsHorizontalScrollIndicator={false}
      style={{
        flexGrow: 0,
        borderTopWidth: 1,
        borderColor: theme.color3.val,
        backgroundColor: theme.background.val,
      }}
      contentContainerStyle={{ flexGrow: 1, justifyContent: 'center' }}
    >
      <XStack
        pb={insets.bottom > 0 ? insets.bottom : '$4'}
        px="$3"
        gap="$5"
        items="center"
        justify="space-between"
      >
        {tabs.map((tab) => (
          <TabItem
            key={tab.name}
            tab={tab}
            active={tab.name === activeName}
            waiting={tab.name === 'agents' ? waiting : undefined}
            onPress={() => open(tab.name)}
          />
        ))}
      </XStack>
    </ScrollView>
  );
}
