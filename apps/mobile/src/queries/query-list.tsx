import { Button, EmptyState, FadeIn } from '@tsynapse/ui';
import type { ReactElement } from 'react';
import { FlatList, RefreshControl } from 'react-native';
import { Spinner, Text, View, YStack } from 'tamagui';

import { type ColumnKind, columnStyle, pageEdge, spaceBelow } from '@/components/page-column';
import { useContentSize } from '@/navigation/layout-store';

import { QueryView, type QueryState } from './query-view';
import { loadMore, type LoadableQuery } from './load-more';
import { MovingRowView } from './moving-row-view';
import { useManualRefresh } from './use-manual-refresh';
import { useMovingRows } from './use-moving-rows';

const usualGap = 12;
const equalShare = { grow: 1, shrink: 1, flexBasis: 0 } as const;

type QueryListProps<Item> = {
  readonly query: QueryState<readonly Item[]> &
    LoadableQuery & { readonly isFetchNextPageError?: boolean };
  readonly first?: readonly Item[];
  readonly header?: ReactElement;
  readonly loading: string;
  readonly failed: string;
  readonly empty: { readonly title: string; readonly message: string };
  readonly renderItem: (item: Item) => ReactElement;
  readonly keyOf: (item: Item) => string;
  readonly minColumnWidth?: number;
  readonly column?: ColumnKind;
  readonly gap?: number;
};

type FooterProps = {
  readonly loading: boolean | undefined;
  readonly failed: boolean | undefined;
  readonly onRetry: () => void;
};

export function ListFooter({ loading, failed, onRetry }: FooterProps) {
  if (loading) {
    return (
      <FadeIn>
        <Spinner p="$4" color="$color" />
      </FadeIn>
    );
  }
  if (!failed) return null;
  return (
    <FadeIn>
      <YStack items="center" gap="$2" p="$4">
        <Text color="$textMuted">Could not load more.</Text>
        <Button onPress={onRetry}>Load more</Button>
      </YStack>
    </FadeIn>
  );
}

export function QueryList<Item>({
  query,
  first = [],
  header,
  loading,
  failed,
  empty,
  renderItem,
  keyOf,
  minColumnWidth = 360,
  column,
  gap = usualGap,
}: QueryListProps<Item>) {
  const { width } = useContentSize();
  const { refreshing, refresh } = useManualRefresh(query.refetch);
  const { data, error, dataUpdatedAt, refetch, isFetchNextPageError } = query;
  const { fetchStatus, hasNextPage, isFetchingNextPage, fetchNextPage } = query;
  const columns = Math.max(1, Math.floor(width / minColumnWidth));
  const loadNextPage = () =>
    void loadMore({ fetchStatus, hasNextPage, isFetchingNextPage, fetchNextPage, refetch });
  const listError = isFetchNextPageError ? null : error;
  const { rows, markClosed } = useMovingRows({
    rows: [...first, ...(data ?? [])],
    keyOf,
    still: columns > 1,
  });

  return (
    <QueryView
      query={{ data, error: listError, dataUpdatedAt, refetch }}
      loading={loading}
      failed={failed}
    >
      {() => (
        <FlatList
          key={columns}
          testID="query-list"
          data={rows}
          numColumns={columns}
          keyExtractor={({ key }) => key}
          renderItem={({ item }) => (
            <View {...(columns > 1 ? equalShare : {})} maxW={`${100 / columns}%`}>
              <MovingRowView moves={item.moves} onClosed={() => markClosed(item.key)}>
                {renderItem(item.row)}
              </MovingRowView>
            </View>
          )}
          columnWrapperStyle={columns > 1 ? { gap } : undefined}
          contentContainerStyle={{
            flexGrow: 1,
            gap,
            padding: pageEdge,
            paddingBottom: spaceBelow,
            ...(column ? columnStyle(column) : {}),
          }}
          refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
          onEndReached={isFetchNextPageError ? undefined : loadNextPage}
          ListHeaderComponent={header}
          ListEmptyComponent={<EmptyState title={empty.title} message={empty.message} />}
          ListFooterComponent={
            <ListFooter
              loading={isFetchingNextPage}
              failed={isFetchNextPageError}
              onRetry={loadNextPage}
            />
          }
        />
      )}
    </QueryView>
  );
}
