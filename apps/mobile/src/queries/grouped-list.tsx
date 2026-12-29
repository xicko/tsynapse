import { GroupPart, Text } from '@tsynapse/ui';
import type { ComponentProps, ReactElement } from 'react';

import { QueryList } from './query-list';
import { withRows } from './with-data';

export type ItemGroup<Item> = {
  readonly label?: string;
  readonly items: readonly Item[];
};

export type GroupedRow<Item> =
  | { readonly key: string; readonly label: string; readonly top: boolean }
  | {
      readonly key: string;
      readonly item: Item;
      readonly first: boolean;
      readonly last: boolean;
    };

type ListProps<Item> = ComponentProps<typeof QueryList<Item>>;

type GroupedListProps<Item> = Pick<
  ListProps<Item>,
  | 'query'
  | 'above'
  | 'header'
  | 'headerStays'
  | 'loading'
  | 'shape'
  | 'failed'
  | 'empty'
  | 'keyOf'
  | 'listId'
  | 'renderItem'
  | 'testID'
> & {
  readonly groupsOf?: (items: readonly Item[]) => readonly ItemGroup<Item>[];
};

export function groupedRows<Item>(
  groups: readonly ItemGroup<Item>[],
  keyOf: (item: Item) => string,
) {
  return groups
    .filter(({ items }) => items.length > 0)
    .flatMap(({ label, items }, place): GroupedRow<Item>[] => [
      ...(label ? [{ key: `group:${label}`, label, top: place === 0 }] : []),
      ...items.map((item, index) => ({
        key: keyOf(item),
        item,
        first: index === 0,
        last: index === items.length - 1,
      })),
    ]);
}

type GroupHeadingProps = { readonly top: boolean; readonly children: string };

function GroupHeading({ top, children }: GroupHeadingProps) {
  return (
    <Text
      role="heading"
      px="$1"
      pt={top ? 0 : '$4'}
      pb="$2"
      fontSize="$2"
      fontWeight="600"
      color="$textMuted"
    >
      {children}
    </Text>
  );
}

type GroupedRowViewProps<Item> = {
  readonly row: GroupedRow<Item>;
  readonly renderItem: (item: Item) => ReactElement;
};

export function GroupedRowView<Item>({ row, renderItem }: GroupedRowViewProps<Item>) {
  if ('label' in row) return <GroupHeading top={row.top}>{row.label}</GroupHeading>;
  return (
    <GroupPart first={row.first} last={row.last}>
      {renderItem(row.item)}
    </GroupPart>
  );
}

const inOneGroup = <Item,>(items: readonly Item[]): readonly ItemGroup<Item>[] => [{ items }];

export function GroupedList<Item>({
  query,
  keyOf,
  renderItem,
  groupsOf = inOneGroup,
  ...rest
}: GroupedListProps<Item>): ReactElement {
  const rows = query.data && groupedRows(groupsOf(query.data), keyOf);
  return (
    <QueryList<GroupedRow<Item>>
      {...rest}
      query={withRows(query, rows)}
      keyOf={({ key }) => key}
      renderItem={(row) => <GroupedRowView row={row} renderItem={renderItem} />}
      minColumnWidth={Infinity}
      column="list"
      gap={0}
      shapes={1}
    />
  );
}
