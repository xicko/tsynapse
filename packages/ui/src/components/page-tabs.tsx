import type { X } from '@tamagui/lucide-icons';
import { useEffect, useEffectEvent, useRef, useState, type ReactNode } from 'react';
import {
  ScrollView,
  View as Box,
  type LayoutChangeEvent,
  type ScrollViewInstance,
} from 'react-native';
import { useReducedMotion } from 'react-native-reanimated';
import { Tabs, Text, View } from 'tamagui';

import { faded } from '../theme/faded';
import { focusRing } from '../theme/focus-ring';
import { oneOff } from '../theme/one-off';

import { reachable } from './pressable';
import { Swap } from './swap';
import { TabLine, type TabPlace } from './tab-line';

const rowHeight = 44;
const insideTab = 12;
const besideTabs = 4;
const nextOnePeeks = 40;
const widestLabel = 220;
const aboveTheLine = oneOff(-6, 'the line below the chosen tab stays free');
const showsRealFocus = { forceStyle: undefined };

export type PageTab<Name extends string> = {
  readonly name: Name;
  readonly label: string;
  readonly icon: typeof X;
  readonly count?: number | undefined;
};

type PageTabsProps<Name extends string> = {
  readonly label: string;
  readonly tabs: readonly PageTab<Name>[];
  readonly selected: Name;
  readonly onSelect: (name: Name) => void;
  readonly instead?: ReactNode;
  readonly waitsForPress?: boolean;
  readonly children: ReactNode;
};

type Widths = Readonly<Record<string, number>>;

function placeOf(tabs: readonly PageTab<string>[], selected: string, widths: Widths) {
  let left = besideTabs;
  for (const { name } of tabs) {
    const width = widths[name];
    if (width === undefined) return undefined;
    if (name === selected) return { left, width };
    left += width;
  }
  return undefined;
}

function useKeepInView(selected: string, place: TabPlace | undefined, wholeWidth: number) {
  const isCalm = useReducedMotion();
  const row = useRef<ScrollViewInstance>(null);
  const passed = useRef(0);
  const [seenWidth, setSeenWidth] = useState(0);
  const [first] = useState(selected);
  const isPlaced = place !== undefined && seenWidth > 0;

  const show = useEffectEvent(() => {
    if (!place) return;
    const start = place.left - nextOnePeeks;
    const end = place.left + place.width + nextOnePeeks - seenWidth;
    const wanted = Math.min(Math.max(passed.current, end), start);
    const x = Math.max(0, Math.min(wanted, wholeWidth - seenWidth));
    if (x !== passed.current) row.current?.scrollTo({ x, animated: selected !== first && !isCalm });
  });

  useEffect(() => {
    if (isPlaced) show();
  }, [isPlaced, selected]);

  return {
    ref: row,
    onLayout: ({ nativeEvent }: LayoutChangeEvent) => setSeenWidth(nativeEvent.layout.width),
    onScroll: ({ nativeEvent }: { nativeEvent: { contentOffset: { x: number } } }) => {
      passed.current = nativeEvent.contentOffset.x;
    },
  };
}

type TabFaceProps<Name extends string> = {
  readonly tab: PageTab<Name>;
  readonly chosen: boolean;
  readonly onWidth: (width: number) => void;
};

function TabFace<Name extends string>({ tab, chosen, onWidth }: TabFaceProps<Name>) {
  const { name, label, count = 0, icon: Icon } = tab;
  const color = chosen ? '$accentText' : '$textMuted';
  return (
    <Box
      testID={`place of ${name}`}
      onLayout={({ nativeEvent }) => onWidth(nativeEvent.layout.width)}
    >
      <Tabs.Tab
        {...reachable}
        {...showsRealFocus}
        unstyled
        disableActiveTheme
        value={name}
        aria-label={count > 0 ? `${label}, ${count}` : label}
        flexDirection="row"
        items="center"
        gap="$1.5"
        height={rowHeight}
        px={insideTab}
        borderWidth={0}
        rounded="$4"
        bg="transparent"
        cursor="pointer"
        hoverStyle={{ opacity: faded.hovered }}
        pressStyle={{ opacity: faded.pressed }}
        focusVisibleStyle={{ ...focusRing, outlineOffset: aboveTheLine }}
      >
        <Icon size={18} color={color} />
        <Text maxW={widestLabel} fontSize="$3" fontWeight="500" color={color} numberOfLines={1}>
          {label}
        </Text>
        {count > 0 ? (
          <Text fontSize="$1" fontWeight="600" color="$accentText">
            {count > 99 ? '99+' : count}
          </Text>
        ) : null}
      </Tabs.Tab>
    </Box>
  );
}

function TabRow<Name extends string>({
  label,
  tabs,
  selected,
}: Pick<PageTabsProps<Name>, 'label' | 'tabs' | 'selected'>) {
  const [widths, setWidths] = useState<Widths>({});
  const place = placeOf(tabs, selected, widths);
  const wholeWidth = tabs.reduce((sum, { name }) => sum + (widths[name] ?? 0), 2 * besideTabs);
  const inView = useKeepInView(selected, place, wholeWidth);
  return (
    <ScrollView
      {...inView}
      horizontal
      showsHorizontalScrollIndicator={false}
      scrollEventThrottle={16}
      keyboardShouldPersistTaps="handled"
      style={{ flexGrow: 0 }}
      contentContainerStyle={{ paddingHorizontal: besideTabs }}
    >
      <Tabs.List disablePassBorderRadius aria-label={label}>
        {tabs.map((tab) => (
          <TabFace
            key={tab.name}
            tab={tab}
            chosen={tab.name === selected}
            onWidth={(width) =>
              setWidths((before) =>
                before[tab.name] === width ? before : { ...before, [tab.name]: width },
              )
            }
          />
        ))}
      </Tabs.List>
      {place ? <TabLine at={selected} place={place} /> : null}
    </ScrollView>
  );
}

export function PageTabs<Name extends string>({
  label,
  tabs,
  selected,
  onSelect,
  instead,
  waitsForPress = false,
  children,
}: PageTabsProps<Name>) {
  const choose = (wanted: string) => {
    const tab = tabs.find(({ name }) => name === wanted);
    if (tab) onSelect(tab.name);
  };
  return (
    <Tabs
      flex={1}
      minH={0}
      flexDirection="column"
      orientation="horizontal"
      activationMode={waitsForPress ? 'manual' : 'automatic'}
      value={selected}
      onValueChange={choose}
    >
      <View height={rowHeight + 1} justify="flex-end">
        <View position="absolute" b={0} l={0} r={0} height={1} bg="$borderColor" />
        <Swap quick at={instead ? 'instead' : 'tabs'}>
          {instead ?? <TabRow label={label} tabs={tabs} selected={selected} />}
        </Swap>
      </View>
      <Tabs.Content value={selected} flex={1} minH={0} tabIndex={-1}>
        {children}
      </Tabs.Content>
    </Tabs>
  );
}
