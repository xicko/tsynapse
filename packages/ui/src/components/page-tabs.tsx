import type { X } from '@tamagui/lucide-icons';
import { createContext, use, useLayoutEffect, useState, type ReactNode } from 'react';
import { ScrollView, View as Box } from 'react-native';
import { Tabs, View } from 'tamagui';

import { scale } from '../theme/scale';
import { faded } from '../theme/faded';
import { focusRing } from '../theme/focus-ring';
import { oneOff } from '../theme/one-off';

import { reachable } from './pressable';
import { Reveal } from './reveal';
import { Swap } from './swap';
import { TabLine } from './tab-line';
import { useChosenInView } from './chosen-in-view';
import { Text } from './text';

const rowHeight = scale.size[8];
const insideTab = scale.space[3];
const besideTabs = scale.space[1];
const widestLabel = scale.width.short;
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
  readonly isRowShown?: boolean;
  readonly waitsForPress?: boolean;
  readonly columnWidth?: number;
  readonly children: ReactNode;
};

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
        <Icon size={scale.icon.standard} color={color} />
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
  columnWidth,
}: Pick<PageTabsProps<Name>, 'label' | 'tabs' | 'selected' | 'columnWidth'>) {
  const names = tabs.map(({ name }) => name);
  const { row, place, setWidth } = useChosenInView(names, selected, besideTabs);
  return (
    <ScrollView
      {...row}
      horizontal
      showsHorizontalScrollIndicator={false}
      scrollEventThrottle={16}
      keyboardShouldPersistTaps="handled"
      style={{ flexGrow: 0, width: '100%', maxWidth: columnWidth, alignSelf: 'center' }}
      contentContainerStyle={{ paddingHorizontal: besideTabs }}
    >
      <Tabs.List disablePassBorderRadius aria-label={label}>
        {tabs.map((tab) => (
          <TabFace
            key={tab.name}
            tab={tab}
            chosen={tab.name === selected}
            onWidth={(width) => setWidth(tab.name, width)}
          />
        ))}
      </Tabs.List>
      {place ? <TabLine at={selected} place={place} /> : null}
    </ScrollView>
  );
}

const LendContext = createContext<(row: ReactNode) => void>(() => undefined);

export function InsteadOfTabs({ children }: { readonly children: ReactNode }) {
  const lend = use(LendContext);
  useLayoutEffect(() => lend(children), [lend, children]);
  useLayoutEffect(() => () => lend(undefined), [lend]);
  return null;
}

type LendingHeadProps = { readonly head: ReactNode; readonly children: ReactNode };

export function LendingHead({ head, children }: LendingHeadProps) {
  const [lent, lend] = useState<ReactNode>();
  return (
    <>
      <Swap quick at={lent ? 'instead' : 'head'}>
        {lent ?? head}
      </Swap>
      <View flex={1} minH={0}>
        <LendContext value={lend}>{children}</LendContext>
      </View>
    </>
  );
}

export function PageTabs<Name extends string>({
  label,
  tabs,
  selected,
  onSelect,
  instead,
  isRowShown = true,
  waitsForPress = false,
  columnWidth,
  children,
}: PageTabsProps<Name>) {
  const [lent, lend] = useState<ReactNode>();
  const other = instead ?? lent;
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
      <Reveal open={isRowShown}>
        <View height={rowHeight + scale.line.hairline} justify="flex-end">
          <View
            position="absolute"
            b={0}
            l={0}
            r={0}
            height={scale.line.hairline}
            bg="$borderColor"
          />
          <Swap quick at={other ? 'instead' : 'tabs'}>
            {other ?? <TabRow {...{ label, tabs, selected, columnWidth }} />}
          </Swap>
        </View>
      </Reveal>
      <Tabs.Content value={selected} flex={1} minH={0} tabIndex={-1}>
        <LendContext value={lend}>{children}</LendContext>
      </Tabs.Content>
    </Tabs>
  );
}
