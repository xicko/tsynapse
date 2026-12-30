import { t } from '@lingui/core/macro';
import { ChevronDown, Filter, Search, Settings, X } from '@tamagui/lucide-icons';
import { Button, IconButton, Reveal, scale, SearchField, showMenu, Text } from '@tsynapse/ui';
import type { PageTab } from '@tsynapse/ui';
import { router } from 'expo-router';
import { useState } from 'react';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { View, XStack, YStack } from 'tamagui';

import { ConnectionLine } from '@/events/connection-line';
import { useHubMissing } from '@/events/connection-watch';
import { useHasSidebar } from '@/navigation/layout-store';
import { openSheet } from '@/sheets/open-sheet';

import { AskButton } from '../questions/ask-box';
import { isNarrowed, type SessionFilter } from '../search/session-filter';

type Finding = {
  readonly typed: string;
  readonly filter: SessionFilter;
  readonly onType: (text: string) => void;
  readonly onFilter: (filter: SessionFilter) => void;
};

type ListHeadProps<Name extends string> = {
  readonly tabs: readonly PageTab<Name>[];
  readonly selected: Name;
  readonly onSelect: (name: Name) => void;
  readonly finding: Finding | undefined;
};

function PartsButton<Name extends string>({
  tabs,
  selected,
  onSelect,
}: Omit<ListHeadProps<Name>, 'finding'>) {
  const isNarrow = !useHasSidebar();
  const label = tabs.find(({ name }) => name === selected)?.label ?? '';
  const parts = tabs.map((tab) => ({
    name: tab.name,
    label: tab.label,
    icon: tab.icon,
    detail: tab.count ? String(tab.count) : undefined,
    chosen: tab.name === selected,
    run: () => onSelect(tab.name),
  }));
  const settings = {
    name: 'settings',
    label: t`Settings`,
    icon: Settings,
    run: () => router.push('/settings'),
  };
  return (
    <Button
      look="ghost"
      height="$true"
      px="$2"
      shrink={1}
      minW={0}
      aria-haspopup="menu"
      aria-label={t`${label}, other parts of agents`}
      onPress={(pressed) =>
        showMenu(t`Parts of agents`, isNarrow ? [...parts, settings] : parts, pressed)
      }
    >
      <XStack items="center" gap="$1.5" minW={0}>
        <Text
          role="heading"
          shrink={1}
          fontSize={isNarrow ? '$6' : '$3'}
          fontWeight="600"
          numberOfLines={1}
        >
          {label}
        </Text>
        <ChevronDown size="$icon.small" color="$textFaint" />
      </XStack>
    </Button>
  );
}

function FindButtons({
  finding: { filter, onFilter },
  isSearching,
  onSearch,
}: {
  readonly finding: Finding;
  readonly isSearching: boolean;
  readonly onSearch: () => void;
}) {
  const chooseFilter = async () => {
    const chosen = await openSheet('session-filter-sheet', { filter });
    if (chosen) onFilter(chosen);
  };
  return (
    <XStack>
      <AskButton />
      <IconButton
        label={isSearching ? t`Close the search` : t`Search agents`}
        icon={isSearching ? X : Search}
        iconSize="$icon.standard"
        iconColor="$textMuted"
        onPress={onSearch}
      />
      <IconButton
        label={t`Filter`}
        icon={Filter}
        iconSize="$icon.standard"
        {...(isNarrowed(filter) ? { look: 'selected' as const } : { iconColor: '$textMuted' })}
        onPress={() => void chooseFilter()}
      />
    </XStack>
  );
}

export function ListHead<Name extends string>({ finding, ...parts }: ListHeadProps<Name>) {
  const { top } = useSafeAreaInsets();
  const isMissing = useHubMissing();
  const isNarrow = !useHasSidebar();
  const typed = finding?.typed ?? '';
  const [isOpened, setIsOpened] = useState(false);
  const isSearching = finding !== undefined && (isOpened || typed !== '');
  const toggleSearch = () => {
    if (isSearching) finding.onType('');
    setIsOpened(!isSearching);
  };
  return (
    <YStack pt={top}>
      <XStack
        height={isNarrow ? '$bar' : scale.size[8]}
        items="center"
        justify="space-between"
        gap="$1"
        px="$2"
      >
        <View shrink={1} minW={0}>
          <PartsButton {...parts} />
        </View>
        {isMissing && isNarrow ? <ConnectionLine /> : null}
        {finding ? (
          <FindButtons finding={finding} isSearching={isSearching} onSearch={toggleSearch} />
        ) : null}
      </XStack>
      <Reveal open={isSearching}>
        {isSearching ? (
          <XStack px="$3" pb="$2">
            <SearchField
              label={t`Search agents`}
              value={typed}
              autoFocus={isOpened}
              onChange={finding.onType}
            />
          </XStack>
        ) : null}
      </Reveal>
    </YStack>
  );
}
