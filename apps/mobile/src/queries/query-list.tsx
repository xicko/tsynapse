import { Button, EmptyState } from '@tsynapse/ui';
import type { ReactElement } from 'react';
import { FlatList, RefreshControl } from 'react-native';
import { Spinner, Text, View, YStack } from 'tamagui';

import { type ColumnKind, columnStyle, pageEdge } from '@/components/page-column';
import { useContentSize } from '@/navigation/layout-store';

import { QueryView, type QueryState } from './query-view';
import { loadMore, type LoadableQuery } from './load-more';
import { useManualRefresh } from './use-manual-refresh';

const usualGap = 12;
const equalShare = { grow: 1, shrink: 1, flexBasis: 0 } as const;

type QueryListProps<Item> = {
  readonly query: QueryState<readonly Item[]> &
    LoadableQuery & { readonly isFetchNextPageError?: boolean };
  readonly loading: string;
  readonly failed: string;
  readonly empty: { readonly title: string; readonly message: string };
  readonly renderItem: (item: Item) => ReactElement;
  readonly keyOf: (item: Item) => string;
  readonly minColumnWidth?: number;
  readonly column?: ColumnKind;
  readonly gap?: number;
  readonly spareEnd?: number;
};

type FooterProps = {
  readonly loading: boolean | undefined;
  readonly failed: boolean | undefined;
  readonly onRetry: () => void;
};

export function ListFooter({ loading, failed, onRetry }: FooterProps) {
  if (loading) return <Spinner p="$4" color="$color" />;
  if (!failed) return null;
  return (
    <YStack items="center" gap="$2" p="$4">
      <Text color="$textMuted">Could not load more.</Text>
      <Button onPress={onRetry}>Load more</Button>
    </YStack>
  );
}

export function QueryList<Item>({
  query,
  loading,
  failed,
  empty,
  renderItem,
  keyOf,
  minColumnWidth = 360,
  column,
  gap = usualGap,
  spareEnd = 0,
}: QueryListProps<Item>) {
  const { width } = useContentSize();
  const { refreshing, refresh } = useManualRefresh(query.refetch);
  const { data, error, dataUpdatedAt, refetch, isFetchNextPageError } = query;
  const { fetchStatus, hasNextPage, isFetchingNextPage, fetchNextPage } = query;
  const columns = Math.max(1, Math.floor(width / minColumnWidth));
  const loadNextPage = () =>
    void loadMore({ fetchStatus, hasNextPage, isFetchingNextPage, fetchNextPage, refetch });
  const listError = isFetchNextPageError ? null : error;

  return (
    <QueryView
      query={{ data, error: listError, dataUpdatedAt, refetch }}
      loading={loading}
      failed={failed}
    >
      {(items) => (
        <FlatList
          key={columns}
          testID="query-list"
          data={items}
          numColumns={columns}
          keyExtractor={keyOf}
          renderItem={({ item }) => (
            <View {...(columns > 1 ? equalShare : {})} maxW={`${100 / columns}%`}>
              {renderItem(item)}
            </View>
          )}
          columnWrapperStyle={columns > 1 ? { gap } : undefined}
          contentContainerStyle={{
            flexGrow: 1,
            gap,
            padding: pageEdge,
            paddingBottom: pageEdge + spareEnd,
            ...(column ? columnStyle(column) : {}),
          }}
          refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
          onEndReached={isFetchNextPageError ? undefined : loadNextPage}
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
