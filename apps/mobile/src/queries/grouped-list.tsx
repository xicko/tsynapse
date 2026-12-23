import { GroupPart } from '@tsynapse/ui';
import type { ComponentProps, ReactElement } from 'react';
import { Text } from 'tamagui';

import { readingWidth } from './feed-list';
import { QueryList } from './query-list';

export type ItemGroup<Item> = {
  readonly label?: string;
  readonly items: readonly Item[];
};

type GroupedRow<Item> =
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
  'query' | 'loading' | 'failed' | 'empty' | 'keyOf' | 'renderItem' | 'spareEnd'
> & {
  readonly groupsOf?: (items: readonly Item[]) => readonly ItemGroup<Item>[];
};

function rowsOf<Item>(groups: readonly ItemGroup<Item>[], keyOf: (item: Item) => string) {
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

export function GroupedList<Item>({
  query,
  keyOf,
  renderItem,
  groupsOf = (items) => [{ items }],
  ...rest
}: GroupedListProps<Item>): ReactElement {
  const rows = query.data && rowsOf(groupsOf(query.data), keyOf);
  return (
    <QueryList<GroupedRow<Item>>
      {...rest}
      query={{ ...query, data: rows }}
      keyOf={({ key }) => key}
      renderItem={(row) =>
        'label' in row ? (
          <GroupHeading top={row.top}>{row.label}</GroupHeading>
        ) : (
          <GroupPart first={row.first} last={row.last}>
            {renderItem(row.item)}
          </GroupPart>
        )
      }
      minColumnWidth={Infinity}
      maxColumnWidth={readingWidth}
      gap={0}
    />
  );
}
