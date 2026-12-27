import { t } from '@lingui/core/macro';
import type { Terminal } from '@tsynapse/api';
import {
  ChevronDown,
  Columns2,
  Plus,
  Rows2,
  Server,
  Settings2,
  SquareTerminal,
} from '@tamagui/lucide-icons';
import { Button, HeaderButton, type MenuItem, showMenu, Text } from '@tsynapse/ui';
import type { Ref } from 'react';
import { View, XStack, YStack, type TamaguiElement } from 'tamagui';

import { ConnectionLine } from '@/events/connection-line';
import { useArrowShortcut, useShortcut } from '@/keyboard/use-shortcut';
import type { Direction } from '@/navigation/split/layout';
import { lettersInHeader } from '@/theme/app-theme';

import type { Split } from './split/use-split';

const mostOffered = 8;

const ways = [
  { direction: 'right', icon: Columns2, title: t`Divide to the right` },
  { direction: 'down', icon: Rows2, title: t`Divide downwards` },
] as const;

type SelectorProps = {
  readonly ref: Ref<TamaguiElement>;
  readonly name: string;
  readonly onPress: () => void;
};

export function TerminalSelector({ ref, name, onPress }: SelectorProps) {
  return (
    <Button
      ref={ref}
      look="ghost"
      height="$true"
      px="$3"
      maxW="100%"
      aria-label={t`Terminal: ${name}`}
      onPress={onPress}
    >
      <YStack items="center" maxW="100%">
        <XStack items="center" gap="$2" maxW="100%">
          <Text {...lettersInHeader} shrink={1} fontWeight="600" numberOfLines={1}>
            {name}
          </Text>
          <View shrink={0}>
            <ChevronDown size="$icon.standard" />
          </View>
        </XStack>
        <ConnectionLine />
      </YStack>
    </Button>
  );
}

export type OtherTerminal = Pick<Terminal, 'id'> & { readonly name: string };

type ActionsProps = {
  readonly split: Split;
  readonly here: string;
  readonly others: readonly OtherTerminal[];
  readonly keysWork: boolean;
  readonly onNew: (direction: Direction) => void;
  readonly onElsewhere: (direction: Direction) => void;
  readonly onOptions: () => void;
};

export function TerminalActions({
  split,
  here,
  others,
  keysWork,
  onNew,
  onElsewhere,
  onOptions,
}: ActionsProps) {
  const { isWide, isDivided, obstacleOf, add, goTo } = split;
  const open = (direction: Direction) => () => {
    if (obstacleOf(direction) === undefined) onNew(direction);
  };
  useShortcut('d', open('right'), { enabled: isWide && keysWork, inTerminal: 'd' });
  useShortcut('e', open('down'), { enabled: isWide && keysWork, inTerminal: 'e' });
  useArrowShortcut(goTo, isDivided && keysWork);

  const itemsFor = (direction: Direction): readonly MenuItem[] => [
    { name: 'new', label: t`New terminal on ${here}`, icon: Plus, run: () => onNew(direction) },
    ...others.slice(0, mostOffered).map(({ id, name }) => ({
      name: id,
      label: name,
      icon: SquareTerminal,
      run: () => add(id, direction),
    })),
    {
      name: 'elsewhere',
      label: t`Another computer or folder…`,
      icon: Server,
      run: () => onElsewhere(direction),
    },
  ];

  return (
    <XStack>
      {isWide
        ? ways.map(({ direction, icon, title }) => {
            const obstacle = obstacleOf(direction);
            return (
              <View key={direction} mr="$-3">
                <HeaderButton
                  label={obstacle ? `${title}. ${obstacle}` : title}
                  icon={icon}
                  opensMenu
                  disabled={obstacle !== undefined}
                  onPress={(event) => showMenu(title, itemsFor(direction), event)}
                />
              </View>
            );
          })
        : null}
      <HeaderButton label={t`Terminal options`} icon={Settings2} onPress={onOptions} />
    </XStack>
  );
}
