import { motion, settle } from '@tsynapse/ui';
import { router, type Tabs } from 'expo-router';
import { useEffect, useRef, useState, type ComponentProps } from 'react';
import { ScrollView, useWindowDimensions, type ScrollViewInstance } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import Animated, { cubicBezier, useReducedMotion } from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, XStack } from 'tamagui';

import { arrowKeys } from './arrow-keys';
import { offsetToShow, placeWidth, sidesWithNotice } from './bar-places';
import { settingsPage } from './places';
import { TabItem } from './tab-item';
import { useTabOrder } from './tab-order-store';
import { tabNamed } from './tabs';
import { useNotices } from './use-notices';
import { useRanking } from './use-ranking';

type TabBarProps = Parameters<NonNullable<ComponentProps<typeof Tabs>['tabBar']>>[0];

const curve = cubicBezier(...settle);
const nothingBeside = { before: false, after: false };
const arrange = () => void SheetManager.show('tab-order-sheet');

function MoreToSee({ side, shown }: { readonly side: 'l' | 'r'; readonly shown: boolean }) {
  const duration = useReducedMotion() ? 0 : motion.standard;
  return (
    <View
      position="absolute"
      t={5}
      {...(side === 'l' ? { l: 3 } : { r: 3 })}
      pointerEvents="none"
      aria-hidden
    >
      <Animated.View
        testID={shown ? 'notice-beside' : undefined}
        style={{
          opacity: shown ? 1 : 0,
          transitionProperty: 'opacity',
          transitionDuration: duration,
          transitionTimingFunction: curve,
        }}
      >
        <View width={7} height={7} rounded={4} bg="$dangerText" />
      </Animated.View>
    </View>
  );
}

export function TabBar({ state, emitter, navigateToTab }: TabBarProps) {
  const insets = useSafeAreaInsets();
  const { width: windowWidth, fontScale } = useWindowDimensions();
  const isCalm = useReducedMotion();
  const notices = useNotices();
  const order = useTabOrder((store) => store.order);
  useRanking();
  const bar = useRef<ScrollViewInstance>(null);
  const offset = useRef(0);
  const isDrawn = useRef(false);
  const [beside, setBeside] = useState(nothingBeside);

  const places = order.flatMap((name) => tabNamed(name) ?? []);
  const count = places.length + 1;
  const room = windowWidth - insets.left - insets.right;
  const width = placeWidth(room, count, fontScale);
  const activeName = state.routes[state.index]?.name;
  const activeIndex = places.findIndex(({ name }) => name === activeName);
  const noticed = [...order, settingsPage.name]
    .flatMap((name, index) => (notices[name] ? [index] : []))
    .join();

  const look = (at: number) => {
    offset.current = at;
    const indexes = noticed ? noticed.split(',').map(Number) : [];
    const next = sidesWithNotice(indexes, width, { offset: at, room });
    setBeside((now) => (now.before === next.before && now.after === next.after ? now : next));
  };

  const follow = (animated: boolean) => {
    const before = offset.current;
    const at = offsetToShow(Math.max(0, activeIndex), { width, count, offset: before, room });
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
  useEffect(() => now.current.look(offset.current), [noticed, width, room]);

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
      bg="$surface"
      borderTopWidth={1}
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
          <XStack testID="tab-list" role="tablist" {...arrowKeys}>
            {places.map(({ name, title, icon, ...more }) => (
              <TabItem
                key={name}
                caption={'short' in more ? more.short : title}
                role="tab"
                title={title}
                icon={icon}
                width={width}
                active={name === activeName}
                notice={notices[name]}
                onPress={() => open(name)}
                onLongPress={arrange}
              />
            ))}
          </XStack>
          <TabItem
            {...settingsPage}
            caption={settingsPage.title}
            role="button"
            width={width}
            active={false}
            notice={notices.settings}
            onPress={() => router.push('/settings')}
            onLongPress={arrange}
          />
        </ScrollView>
        <MoreToSee side="l" shown={beside.before} />
        <MoreToSee side="r" shown={beside.after} />
      </View>
    </View>
  );
}
