import { ArrowDown, ArrowUp } from '@tamagui/lucide-icons';
import { Button, EmptyState } from '@tsynapse/ui';
import { useEffect, useRef, type ReactElement } from 'react';
import { FlatList, RefreshControl } from 'react-native';
import { View } from 'tamagui';

import { type ColumnKind, columnStyle } from '@/components/page-column';

import type { FeedItem } from './feed-pages';
import { ListFooter } from './query-list';
import { QueryView } from './query-view';
import type { FeedView } from './use-feed';
import { useManualRefresh } from './use-manual-refresh';

const spareEnd = 160;
const besideField = 12;

type FeedListProps<Item, FeedRow> = {
  readonly feed: FeedView<Item>;
  readonly loading: string;
  readonly failed: string;
  readonly empty: { readonly title: string; readonly message: string };
  readonly countNew: (waiting: number, late: number) => string;
  readonly rowsOf: (items: readonly Item[]) => readonly FeedRow[];
  readonly keyOf: (row: FeedRow) => string;
  readonly isHeading?: (row: FeedRow) => boolean;
  readonly renderRow: (row: FeedRow) => ReactElement;
  readonly newestAt?: 'top' | 'bottom';
  readonly gap: number;
  readonly column?: ColumnKind;
};

function useRowsBehindFolds(
  oldest: string | undefined,
  rowCount: number,
  loadOlder: () => void,
): void {
  const before = useRef<{ readonly oldest: string; readonly rowCount: number }>(undefined);
  useEffect(() => {
    const last = before.current;
    before.current = oldest === undefined ? undefined : { oldest, rowCount };
    if (last && oldest !== undefined && oldest < last.oldest && rowCount === last.rowCount) {
      loadOlder();
    }
  }, [oldest, rowCount, loadOlder]);
}

export function FeedList<Item extends FeedItem, FeedRow>({
  feed,
  loading,
  failed,
  empty,
  countNew,
  rowsOf,
  keyOf,
  isHeading = () => false,
  renderRow,
  newestAt = 'top',
  gap,
  column,
}: FeedListProps<Item, FeedRow>) {
  const {
    items,
    waiting,
    late,
    error,
    dataUpdatedAt,
    refetch,
    loadOlder,
    loadingOlder,
    olderFailed,
  } = feed;
  const { refreshing, refresh } = useManualRefresh(refetch);
  const upwards = newestAt === 'bottom';
  const rows = items && rowsOf(items);
  useRowsBehindFolds(items?.at(-1)?.id, rows?.length ?? 0, loadOlder);

  return (
    <View flex={1} opacity={feed.changing ? 0.5 : 1}>
      <QueryView
        query={{ data: rows, error, dataUpdatedAt, refetch }}
        loading={loading}
        failed={failed}
      >
        {(shown) => (
          <FlatList
            key={feed.listId}
            ref={feed.list}
            testID="feed-list"
            data={shown}
            inverted={upwards && shown.length > 0}
            keyExtractor={keyOf}
            renderItem={({ item }) => renderRow(item)}
            stickyHeaderIndices={shown.flatMap((row, index) => (isHeading(row) ? [index] : []))}
            style={{ flex: 1 }}
            contentContainerStyle={{
              ...(column ? columnStyle(column) : {}),
              flexGrow: 1,
              gap,
              paddingTop: upwards ? besideField : 0,
              paddingBottom: upwards ? 0 : spareEnd,
            }}
            keyboardShouldPersistTaps="handled"
            initialNumToRender={12}
            windowSize={11}
            scrollEventThrottle={16}
            onScroll={({ nativeEvent }) => feed.followScroll(nativeEvent.contentOffset.y)}
            onEndReached={olderFailed ? undefined : loadOlder}
            refreshControl={
              upwards ? undefined : <RefreshControl refreshing={refreshing} onRefresh={refresh} />
            }
            ListEmptyComponent={<EmptyState title={empty.title} message={empty.message} />}
            ListFooterComponent={
              <ListFooter loading={loadingOlder} failed={olderFailed} onRetry={loadOlder} />
            }
          />
        )}
      </QueryView>
      <View
        role="status"
        position="absolute"
        l={0}
        r={0}
        {...(upwards ? { b: 12 } : { t: 12 })}
        items="center"
        pointerEvents="box-none"
      >
        {waiting > 0 ? (
          <Button
            look="primary"
            rounded={22}
            icon={upwards ? ArrowDown : ArrowUp}
            onPress={feed.showNewest}
          >
            {countNew(waiting, late)}
          </Button>
        ) : null}
      </View>
    </View>
  );
}
