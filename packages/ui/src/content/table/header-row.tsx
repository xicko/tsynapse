import { t } from '@lingui/core/macro';
import { ArrowDown, ArrowUp, ChevronsUpDown } from '@tamagui/lucide-icons';
import { Platform } from 'react-native';
import { styled, View, XStack } from 'tamagui';

import { reachable } from '../../components/pressable';
import { Text } from '../../components/text';
import { focusRing } from '../../theme/focus-ring';

import { usePlaceOf, type Column, type Columns } from './columns';
import { fromTheStart } from './from-the-start';

export type SortDirection = 'ascending' | 'descending' | undefined;

const saidSorted = {
  ascending: t`ascending`,
  descending: t`descending`,
  none: t`not sorted`,
} as const;
const marks = { ascending: ArrowUp, descending: ArrowDown, none: ChevronsUpDown } as const;

const Inside = styled(XStack, {
  width: '100%',
  minH: '$8',
  px: '$3',
  py: '$2',
  gap: '$1',
  items: 'center',
  bg: 'transparent',
  borderWidth: '$0',
  variants: {
    numeric: { true: { flexDirection: 'row-reverse' } },
  } as const,
});

const SortButton = styled(Inside, {
  tag: 'button',
  cursor: 'pointer',
  hoverStyle: { bg: '$surfaceHover' },
  pressStyle: { bg: '$surfacePress' },
  focusVisibleStyle: focusRing,
});

function Title({ children }: { readonly children: string }) {
  return (
    <Text shrink={1} fontSize="$2" fontWeight="600" color="$textMuted">
      {children}
    </Text>
  );
}

function valueOf(direction: SortDirection) {
  return Platform.OS === 'web' ? {} : { 'aria-valuetext': saidSorted[direction ?? 'none'] };
}

type HeaderCellProps<Row> = {
  readonly column: Column<Row>;
  readonly direction: SortDirection;
  readonly onSort: () => void;
};

function HeaderCell<Row>({ column, direction, onSort }: HeaderCellProps<Row>) {
  const { title, numeric = false, sorts = true } = column;
  if (!sorts) {
    return (
      <Inside numeric={numeric}>
        <Title>{title}</Title>
      </Inside>
    );
  }
  const Mark = marks[direction ?? 'none'];
  return (
    <SortButton
      {...reachable}
      {...fromTheStart}
      {...valueOf(direction)}
      role="button"
      aria-label={title}
      numeric={numeric}
      onPress={onSort}
    >
      <Title>{title}</Title>
      <View shrink={0} aria-hidden>
        <Mark size="$icon.small" color={direction ? '$color' : '$textFaint'} />
      </View>
    </SortButton>
  );
}

type HeaderRowProps<Row> = {
  readonly columns: Columns<Row>;
  readonly directionOf: (key: string) => SortDirection;
  readonly sortBy: (key: string) => void;
};

export function HeaderRow<Row>({ columns, directionOf, sortBy }: HeaderRowProps<Row>) {
  const placeOf = usePlaceOf();
  return (
    <XStack role="row" bg="$field">
      {columns.map((column) => {
        const direction = directionOf(column.key);
        return (
          <View
            key={column.key}
            role="columnheader"
            {...(direction ? { 'aria-sort': direction } : {})}
            {...placeOf(column)}
          >
            <HeaderCell column={column} direction={direction} onSort={() => sortBy(column.key)} />
          </View>
        );
      })}
    </XStack>
  );
}
