import { Ellipsis } from '@tamagui/lucide-icons';
import { router, type Tabs } from 'expo-router';
import { useRef, useState, type ComponentProps } from 'react';
import { useWindowDimensions } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { XStack } from 'tamagui';

import { arrangeTabs } from './arrange-tabs';
import { arrowKeys } from './arrow-keys';
import { chooseDestination } from './more-sheet';
import type { Notice } from './notice-mark';
import { MoreItem, TabItem } from './tab-item';
import { estimateLabelWidth, LabelRuler } from './tab-label';
import { dailyTabs, otherTabs, tabs, type Tab } from './tabs';
import { useNotices } from './use-notices';

type TabBarProps = Parameters<NonNullable<ComponentProps<typeof Tabs>['tabBar']>>[0];

const sidePadding = 4;
const more = { title: 'More', icon: Ellipsis } as const;
const firstToLeave: readonly Tab['name'][] = ['storage', 'message'];
const titles = [more.title, ...tabs.map(({ title }) => title)];

export function TabBar({ state, emitter, navigateToTab }: TabBarProps) {
  const insets = useSafeAreaInsets();
  const { width, fontScale } = useWindowDimensions();
  const [measured, setMeasured] = useState<Readonly<Record<string, number>>>({});
  const choosing = useRef(false);
  const notices = useNotices();
  const activeName = state.routes[state.index]?.name;
  const left = insets.left + sidePadding;
  const right = insets.right + sidePadding;

  const widthOf = (title: string) => measured[title] ?? estimateLabelWidth(title, fontScale);
  const { places, moved, moreWidth } = arrangeTabs<Tab>(dailyTabs, firstToLeave, {
    width: width - left - right,
    labelWidth: (name) => widthOf(tabs.find((tab) => tab.name === name)?.title ?? name),
    moreWidth: Math.max(...[more, ...otherTabs].map(({ title }) => widthOf(title))),
  });
  const behindMore = [...moved, ...otherTabs];
  const openBehindMore = behindMore.find(({ name }) => name === activeName);
  const hidden = [...behindMore.map(({ name }) => name), 'settings' as const].flatMap(
    (name) => notices[name] ?? [],
  );

  const open = (name: string) => {
    const route = state.routes.find((candidate) => candidate.name === name);
    if (!route) return;
    const event = emitter.emit({ type: 'tabPress', target: route.key, canPreventDefault: true });
    if (name !== activeName && !event.defaultPrevented) navigateToTab(route.key);
  };

  const openMore = async () => {
    if (choosing.current) return;
    choosing.current = true;
    const problems = Object.fromEntries(
      Object.entries<Notice | undefined>(notices).flatMap(([name, notice]) =>
        notice ? [[name, notice.text]] : [],
      ),
    );
    const chosen = await chooseDestination({ tabs: behindMore, problems });
    choosing.current = false;
    if (chosen === 'nodes' || chosen === 'settings') router.push(`/${chosen}`);
    else if (chosen !== undefined) open(chosen);
  };

  return (
    <XStack
      pl={left}
      pr={right}
      pb={insets.bottom}
      items="center"
      justify="center"
      bg="$surface"
      borderTopWidth={1}
      borderColor="$borderColor"
    >
      <LabelRuler
        titles={titles}
        onMeasure={(title, labelWidth) =>
          setMeasured((known) =>
            known[title] === labelWidth ? known : { ...known, [title]: labelWidth },
          )
        }
      />
      <XStack testID="tab-list" role="tablist" {...arrowKeys} items="center">
        {places.map(({ item: { name, title, icon }, width: placeWidth }) => (
          <TabItem
            key={name}
            title={title}
            icon={icon}
            width={placeWidth}
            active={name === activeName}
            notice={notices[name]}
            onPress={() => open(name)}
          />
        ))}
      </XStack>
      <MoreItem
        {...(openBehindMore ?? more)}
        width={moreWidth}
        active={openBehindMore !== undefined}
        notice={hidden[0]}
        onPress={() => void openMore()}
      />
    </XStack>
  );
}
