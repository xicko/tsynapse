import { t } from '@lingui/core/macro';
import type { Tabs } from 'expo-router';
import { useEffect, useRef, useState, type ComponentProps } from 'react';
import { Platform, ScrollView, useWindowDimensions, type ScrollViewInstance } from 'react-native';
import { useReducedMotion } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, XStack } from 'tamagui';

import { openSheet } from '@/sheets/open-sheet';

import { arrowKeys } from './arrow-keys';
import { offsetToShow, placeWidths, sidesWithNotice } from './bar-places';
import { Fading } from './fading';
import { TabItem } from './tab-item';
import { useTabOrderStore } from './tab-order-store';
import { tabNamed } from './tabs';
import { useLive } from './use-live';
import { useNotices } from './use-notices';
import { useRanking } from './use-ranking';

type TabBarProps = Parameters<NonNullable<ComponentProps<typeof Tabs>['tabBar']>>[0];

const nothingBeside = { before: false, after: false };
const arrange = () => void openSheet('tab-order-sheet');

function MoreToSee({ side, shown }: { readonly side: 'l' | 'r'; readonly shown: boolean }) {
  return (
    <View
      position="absolute"
      t="$1"
      {...(side === 'l' ? { l: '$1' } : { r: '$1' })}
      pointerEvents="none"
      aria-hidden
    >
      <Fading shown={shown} testID="notice-beside">
        <View width="$2" height="$2" rounded="$1" bg="$dangerText" />
      </Fading>
    </View>
  );
}

export function TabBar({ state, emitter, navigateToTab }: TabBarProps) {
  const insets = useSafeAreaInsets();
  const { width: windowWidth, fontScale } = useWindowDimensions();
  const isCalm = useReducedMotion();
  const notices = useNotices();
  const live = useLive();
  const order = useTabOrderStore((store) => store.order);
  useRanking();
  const bar = useRef<ScrollViewInstance>(null);
  const offset = useRef(0);
  const isDrawn = useRef(false);
  const [beside, setBeside] = useState(nothingBeside);

  const places = order.flatMap((name) => tabNamed(name) ?? []);
  const room = windowWidth - insets.left - insets.right;
  const names = places.map(({ title }) => title);
  const widths = placeWidths(room, names, fontScale);
  const activeName = state.routes[state.index]?.name;
  const activeIndex = places.findIndex(({ name }) => name === activeName);
  const noticed = places.flatMap(({ name }, index) => (notices[name] ? [index] : [])).join();

  const look = (at: number) => {
    offset.current = at;
    const indexes = noticed ? noticed.split(',').map(Number) : [];
    const next = sidesWithNotice(indexes, widths, { offset: at, room });
    setBeside((now) => (now.before === next.before && now.after === next.after ? now : next));
  };

  const follow = (animated: boolean) => {
    const before = offset.current;
    const at = offsetToShow(Math.max(0, activeIndex), { widths, offset: before, room });
    if (at !== before) bar.current?.scrollTo({ x: at, animated });
    look(at);
  };
  const start = () => {
    follow(isDrawn.current && !isCalm);
    isDrawn.current = true;
  };

  const now = useRef({ follow, look });
  useEffect(() => {
    now.current = { follow, look };
  });
  useEffect(() => {
    if (isDrawn.current) now.current.follow(!isCalm);
  }, [activeIndex, isCalm]);
  useEffect(() => now.current.look(offset.current), [noticed, order, fontScale, room]);

  const open = (name: string) => {
    const route = state.routes.find((candidate) => candidate.name === name);
    if (!route) return;
    const event = emitter.emit({ type: 'tabPress', target: route.key, canPreventDefault: true });
    if (name !== activeName && !event.defaultPrevented) navigateToTab(route.key);
  };

  return (
    <View
      pl={insets.left}
      pr={insets.right}
      pb={insets.bottom}
      bg="$background"
      borderTopWidth="$line.hairline"
      borderColor="$borderColor"
    >
      <View>
        <ScrollView
          ref={bar}
          horizontal
          showsHorizontalScrollIndicator={false}
          keyboardShouldPersistTaps="handled"
          scrollEventThrottle={32}
          onScroll={({ nativeEvent }) => look(nativeEvent.contentOffset.x)}
          onContentSizeChange={start}
          contentContainerStyle={{ flexGrow: 1, justifyContent: 'center' }}
        >
          <XStack
            testID="tab-list"
            role="tablist"
            {...(Platform.OS === 'web' ? { 'aria-label': t`Pages` } : {})}
            {...arrowKeys}
          >
            {places.map(({ name, title, icon }, index) => (
              <TabItem
                key={name}
                title={title}
                icon={icon}
                width={widths[index] ?? 0}
                active={name === activeName}
                notice={notices[name]}
                live={live[name]}
                onPress={() => open(name)}
                onLongPress={arrange}
              />
            ))}
          </XStack>
        </ScrollView>
        <MoreToSee side="l" shown={beside.before} />
        <MoreToSee side="r" shown={beside.after} />
      </View>
    </View>
  );
}
