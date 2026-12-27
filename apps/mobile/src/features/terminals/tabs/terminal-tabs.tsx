import { t } from '@lingui/core/macro';
import { Plus, X } from '@tamagui/lucide-icons';
import { Button, scale, StatusDot, Text } from '@tsynapse/ui';
import { Toolbar } from '@tsynapse/ui/content/toolbar';
import { useEffect } from 'react';
import { ScrollView } from 'react-native';
import { XStack } from 'tamagui';

import { titleHeight } from '@/navigation/split/layout';

import { revealTab } from './reveal-tab';

const widest = scale.width.short;
const placeOf = (id: string) => `terminal-tab-${id}`;

export type TerminalTab = {
  readonly id: string;
  readonly name: string;
  readonly hasNews: boolean;
  readonly ended: boolean;
};

type TabProps = {
  readonly tab: TerminalTab;
  readonly isActive: boolean;
  readonly onShow: () => void;
  readonly onClose: () => void;
};

function Tab({ tab, isActive, onShow, onClose }: TabProps) {
  const { id, name, hasNews, ended } = tab;
  const written = ended ? t`${name} · ended` : name;
  useEffect(() => {
    if (isActive) revealTab(placeOf(id));
  }, [id, isActive]);
  return (
    <XStack
      id={placeOf(id)}
      flex={1}
      minW="$12"
      maxW={widest}
      items="center"
      borderRightWidth="$line.hairline"
      borderColor="$borderColor"
      bg={isActive ? '$surface' : '$background'}
    >
      <Button
        look="ghost"
        flex={1}
        minW={0}
        height={titleHeight}
        rounded={0}
        pl="$3"
        pr={0}
        gap="$2"
        justify="flex-start"
        aria-label={hasNews ? t`${written}. New output` : written}
        aria-current={isActive ? 'true' : undefined}
        onPress={onShow}
      >
        <XStack flex={1} minW={0} items="center" gap="$2">
          {hasNews ? <StatusDot tone="accent" /> : null}
          <Text
            flex={1}
            minW={0}
            numberOfLines={1}
            text="left"
            fontSize="$2"
            fontWeight={isActive ? '600' : '400'}
            color={isActive ? '$color' : '$textMuted'}
          >
            {written}
          </Text>
        </XStack>
      </Button>
      <Button
        look="ghost"
        width={titleHeight}
        height={titleHeight}
        p={0}
        icon={X}
        aria-label={ended ? t`Close the tab ${name}` : t`Close the tab ${name}. It runs on`}
        onPress={onClose}
      />
    </XStack>
  );
}

type TerminalTabsProps = {
  readonly tabs: readonly TerminalTab[];
  readonly activeId: string | undefined;
  readonly onShow: (terminalId: string) => void;
  readonly onClose: (terminalId: string) => void;
  readonly onNew: () => void;
};

export function TerminalTabs({ tabs, activeId, onShow, onClose, onNew }: TerminalTabsProps) {
  return (
    <Toolbar
      label={t`Open terminals`}
      height={titleHeight}
      gap={0}
      borderBottomWidth="$line.hairline"
      borderColor="$borderColor"
    >
      <ScrollView
        horizontal
        showsHorizontalScrollIndicator={false}
        style={{ flexGrow: 0, flexShrink: 1, flexBasis: tabs.length * widest }}
        contentContainerStyle={{ width: '100%' }}
      >
        {tabs.map((tab) => (
          <Tab
            key={tab.id}
            tab={tab}
            isActive={tab.id === activeId}
            onShow={() => onShow(tab.id)}
            onClose={() => onClose(tab.id)}
          />
        ))}
      </ScrollView>
      <Button
        look="ghost"
        width={titleHeight}
        height={titleHeight}
        p={0}
        icon={Plus}
        aria-label={t`New terminal`}
        onPress={onNew}
      />
    </Toolbar>
  );
}
