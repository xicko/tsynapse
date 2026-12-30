import { t } from '@lingui/core/macro';
import { Button, FadeIn, Text } from '@tsynapse/ui';
import { Waiting } from '@tsynapse/ui/show/waiting';
import { useState, type ReactElement } from 'react';
import { FlatList, RefreshControl } from 'react-native';
import { View, XStack, YStack } from 'tamagui';

import { EmptyPage, type EmptyWords } from '@/components/empty-page';
import {
  type ColumnKind,
  columnStyle,
  columnWidths,
  pageEdge,
  spaceBelow,
} from '@/components/page-column';
import { useTellEmpty } from '@/navigation/details/tell-empty';
import { useContentSize } from '@/navigation/layout-store';

import { QueryView, SavedDataNotes } from './query-view';
import { loadMore } from './load-more';
import { MovingRowView } from './moving-row-view';
import { useManualRefresh } from './use-manual-refresh';
import { useMovingRows } from './use-moving-rows';
import type { ListState } from './with-data';

const usualGap = 12;
const usualShapes = 4;
const equalShare = { grow: 1, shrink: 1, flexBasis: 0 } as const;

type QueryListProps<Item> = {
  readonly query: ListState<Item>;
  readonly first?: readonly Item[];
  readonly above?: ReactElement;
  readonly header?: ReactElement;
  readonly headerStays?: boolean;
  readonly headerWaits?: boolean;
  readonly loading: string;
  readonly shape?: ReactElement;
  readonly shapes?: number;
  readonly failed: string;
  readonly empty: EmptyWords;
  readonly renderItem: (item: Item) => ReactElement;
  readonly keyOf: (item: Item) => string;
  readonly listId?: string;
  readonly minColumnWidth?: number;
  readonly column?: ColumnKind;
  readonly gap?: number;
  readonly edge?: number;
  readonly testID?: string;
};

type FooterProps = {
  readonly loading: boolean | undefined;
  readonly failed: boolean | undefined;
  readonly onRetry: () => void;
};

export function ListFooter({ loading, failed, onRetry }: FooterProps) {
  if (loading) {
    return (
      <View items="center" p="$4">
        <Waiting wordless label={t`Loading more`} />
      </View>
    );
  }
  if (!failed) return null;
  return (
    <FadeIn>
      <YStack items="center" gap="$2" p="$4">
        <Text color="$textMuted">{t`Could not load more.`}</Text>
        <Button onPress={onRetry}>{t`Load more`}</Button>
      </YStack>
    </FadeIn>
  );
}

type ShapeOfRowsProps = {
  readonly shape: ReactElement;
  readonly rows: number;
  readonly columns: number;
  readonly gap: number;
};

function ShapeOfRows({ shape, rows, columns, gap }: ShapeOfRowsProps) {
  return (
    <YStack gap={gap}>
      {Array.from({ length: rows }, (_, row) => (
        <XStack key={row} gap={gap}>
          {Array.from({ length: columns }, (_, column) => (
            <View key={column} {...equalShare}>
              {shape}
            </View>
          ))}
        </XStack>
      ))}
    </YStack>
  );
}

export function QueryList<Item>({
  query,
  first = [],
  above,
  header,
  headerStays = false,
  headerWaits = false,
  loading,
  shape,
  shapes = usualShapes,
  failed,
  empty,
  renderItem,
  keyOf,
  listId,
  minColumnWidth = 360,
  column,
  gap = usualGap,
  edge = pageEdge,
  testID = 'query-list',
}: QueryListProps<Item>) {
  const { width } = useContentSize();
  const { refreshing, refresh } = useManualRefresh(query.refetch);
  const { data, error, errorUpdateCount = 0, dataUpdatedAt, refetch } = query;
  const { fetchStatus, hasNextPage, isFetchingNextPage, isFetchNextPageError, fetchNextPage } =
    query;
  const columns = Math.max(1, Math.floor(width / minColumnWidth));
  const inside = Math.min(width, column ? columnWidths[column] : width) - 2 * edge;
  const mostForOne = (inside - (columns - 1) * gap) / columns;
  const loadNextPage = () =>
    void loadMore({ fetchStatus, hasNextPage, isFetchingNextPage, fetchNextPage, refetch });
  const listError = isFetchNextPageError ? null : error;
  const { rows, markClosed } = useMovingRows({
    rows: [...first, ...(data ?? [])],
    keyOf,
    listId,
    still: columns > 1,
  });

  const listQuery = { data, error: listError, errorUpdateCount, dataUpdatedAt, refetch };
  const isUnread = data === undefined;
  const [wasUnread] = useState(isUnread);
  useTellEmpty(rows.length === 0 && (!isUnread || Boolean(listError)));
  const content = {
    flexGrow: 1,
    gap,
    padding: edge,
    paddingBottom: spaceBelow,
    ...(column ? columnStyle(column) : {}),
  };
  const drawn = shape && <ShapeOfRows shape={shape} rows={shapes} columns={columns} gap={gap} />;
  const states = isUnread ? (
    <QueryView query={listQuery} loading={loading} shape={drawn} failed={failed}>
      {() => null}
    </QueryView>
  ) : undefined;
  const list = (
    <FlatList
      key={columns}
      testID={testID}
      data={rows}
      numColumns={columns}
      keyExtractor={({ key }) => key}
      renderItem={({ item }) => (
        <View {...(columns > 1 ? { ...equalShare, maxW: mostForOne } : {})}>
          <MovingRowView moves={item.moves} onClosed={() => markClosed(item.key)}>
            {renderItem(item.row)}
          </MovingRowView>
        </View>
      )}
      columnWrapperStyle={columns > 1 ? { gap } : undefined}
      contentContainerStyle={content}
      keyboardShouldPersistTaps={headerStays ? 'handled' : 'never'}
      refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
      onEndReached={isUnread || isFetchNextPageError ? undefined : loadNextPage}
      ListHeaderComponent={header}
      ListEmptyComponent={states ?? <EmptyPage {...empty} />}
      ListFooterComponent={
        states && rows.length > 0 ? (
          <View py="$5">{states}</View>
        ) : (
          <ListFooter
            loading={isFetchingNextPage}
            failed={isFetchNextPageError}
            onRetry={loadNextPage}
          />
        )
      }
    />
  );

  if (headerStays) {
    return (
      <View flex={1} minH={0}>
        {isUnread ? null : <SavedDataNotes query={listQuery} appears={wasUnread} />}
        {list}
      </View>
    );
  }
  return (
    <QueryView
      query={listQuery}
      loading={loading}
      shape={
        drawn && (
          <View style={content}>
            {headerWaits ? null : header}
            {drawn}
          </View>
        )
      }
      failed={failed}
    >
      {() =>
        above ? (
          <View flex={1} minH={0}>
            {above}
            {list}
          </View>
        ) : (
          list
        )
      }
    </QueryView>
  );
}
