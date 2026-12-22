import { Ellipsis } from '@tamagui/lucide-icons';
import type { Tabs } from 'expo-router';
import { useRef, useState, type ComponentProps } from 'react';
import { useWindowDimensions } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { XStack } from 'tamagui';

import { useWaitingApprovals } from '@/features/agents/approvals/approval-queries';

import { arrangeTabs, roomyGap, tightGap } from './arrange-tabs';
import { arrowKeys } from './arrow-keys';
import { BarButton } from './bar-button';
import { chooseTab } from './more-tabs-sheet';
import { TabItem } from './tab-item';
import { estimateLabelWidth, LabelRuler } from './tab-label';
import { tabs } from './tabs';

type TabBarProps = Parameters<NonNullable<ComponentProps<typeof Tabs>['tabBar']>>[0];

const sidePadding = 12;

export function TabBar({ state, navigation }: TabBarProps) {
  const insets = useSafeAreaInsets();
  const { width, fontScale } = useWindowDimensions();
  const [measuredLabel, setMeasuredLabel] = useState<number>();
  const choosing = useRef(false);
  const waiting = useWaitingApprovals().data?.length;
  const activeName = state.routes[state.index]?.name;
  const left = insets.left + sidePadding;
  const right = insets.right + sidePadding;
  const { shown, behindMore, roomy } = arrangeTabs(tabs, activeName, {
    width: width - left - right,
    labelWidth: measuredLabel ?? estimateLabelWidth(fontScale),
  });
  const gap = roomy ? roomyGap : tightGap;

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

  const openMore = async () => {
    if (choosing.current) return;
    choosing.current = true;
    const chosen = await chooseTab(behindMore);
    choosing.current = false;
    if (chosen !== undefined) open(chosen);
  };

  return (
    <XStack
      pl={left}
      pr={right}
      pb={insets.bottom > 0 ? insets.bottom : '$4'}
      gap={gap}
      items="center"
      justify="center"
      bg="$background"
      borderTopWidth={1}
      borderColor="$color3"
    >
      <LabelRuler onMeasure={setMeasuredLabel} />
      <XStack
        testID="tab-list"
        role="tablist"
        {...arrowKeys}
        gap={gap}
        items="center"
        grow={roomy ? 0 : shown.length}
        shrink={1}
      >
        {shown.map((tab) => (
          <TabItem
            key={tab.name}
            tab={tab}
            active={tab.name === activeName}
            waiting={tab.name === 'agents' ? waiting : undefined}
            onPress={() => open(tab.name)}
          />
        ))}
      </XStack>
      {behindMore.length > 0 ? (
        <BarButton
          role="button"
          aria-label="More tabs"
          aria-haspopup="dialog"
          onPress={() => void openMore()}
        >
          <Ellipsis strokeWidth={1.3} color="$color8" />
        </BarButton>
      ) : null}
    </XStack>
  );
}
