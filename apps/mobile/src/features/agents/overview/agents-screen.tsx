import { Plus } from '@tamagui/lucide-icons';
import { Button, EmptyState } from '@tsynapse/ui';
import { router } from 'expo-router';
import { useEffect, type ReactElement } from 'react';
import { FlatList, RefreshControl } from 'react-native';
import { Text, View, XStack, YStack } from 'tamagui';

import { pageEdge } from '@/components/page-column';
import { useHub } from '@/hub/hub-session';
import { HeaderAction } from '@/navigation/header-action';
import { useContentSize, useHasSidebar } from '@/navigation/layout-store';
import { ListFooter } from '@/queries/query-list';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { useNow } from '@/time/use-now';

import { startHref } from '../agent-routes';
import { ApprovalCard } from '../approvals/approval-card';
import { useComputers } from '../use-computers';

import { overviewRows, type OverviewRow } from './overview-rows';
import { useSeenStore } from './seen-store';
import { SessionCard } from './session-card';
import { useOverview } from './use-overview';

const gap = 12;
const minColumnWidth = 360;
const minute = 60_000;

type CardRowProps = { readonly columns: number; readonly children: readonly ReactElement[] };

function CardRow({ columns, children }: CardRowProps) {
  return (
    <XStack gap={gap}>
      {Array.from({ length: columns }, (_, column) => (
        <View key={children[column]?.key ?? column} grow={1} shrink={1} flexBasis={0} minW={0}>
          {children[column]}
        </View>
      ))}
    </XStack>
  );
}

function Row({ row, columns }: { readonly row: OverviewRow; readonly columns: number }) {
  const computers = useComputers();
  const now = useNow(minute);
  if (row.kind === 'heading') {
    return (
      <Text role="heading" fontSize="$3" color="$textMuted" mt="$2">
        {row.title}
      </Text>
    );
  }
  return (
    <CardRow columns={columns}>
      {row.kind === 'approvals'
        ? row.items.map((approval) => <ApprovalCard key={approval.id} approval={approval} />)
        : row.items.map((session) => (
            <SessionCard
              key={session.id}
              session={session}
              computer={computers.nameOf(session.nodeId)}
              news={row.news}
              now={now}
            />
          ))}
    </CardRow>
  );
}

const start = {
  label: 'Start an agent',
  icon: Plus,
  onPress: () => router.push(startHref()),
};

function StartBar() {
  return (
    <YStack px={pageEdge} py="$2" bg="$background" borderTopWidth={1} borderColor="$borderColor">
      <Button
        look="primary"
        icon={start.icon}
        width="100%"
        maxW={420}
        self="center"
        onPress={start.onPress}
      >
        {start.label}
      </Button>
    </YStack>
  );
}

export function AgentsScreen() {
  const { hubUrl } = useHub();
  const begin = useSeenStore((state) => state.begin);
  const { width } = useContentSize();
  const { query, recent, loadNextPage } = useOverview();
  const { refreshing, refresh } = useManualRefresh(query.refetch);
  const columns = Math.max(1, Math.floor(width / minColumnWidth));

  useEffect(() => begin(hubUrl), [begin, hubUrl]);

  return (
    <View flex={1} bg="$background">
      <QueryView query={query} loading="Loading agents…" failed="Could not load agents">
        {(overview) => (
          <FlatList
            testID="agents-list"
            data={overviewRows(overview, columns)}
            keyExtractor={({ key }) => key}
            renderItem={({ item }) => <Row row={item} columns={columns} />}
            contentContainerStyle={{ flexGrow: 1, gap, padding: pageEdge }}
            refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
            onEndReached={recent.isFetchNextPageError ? undefined : loadNextPage}
            ListEmptyComponent={
              <EmptyState
                title="No agents yet"
                message="Start Claude Code or Codex on any of your computers and follow it from here."
              />
            }
            ListFooterComponent={
              <ListFooter
                loading={recent.isFetchingNextPage}
                failed={recent.isFetchNextPageError}
                onRetry={loadNextPage}
              />
            }
          />
        )}
      </QueryView>
      {useHasSidebar() ? <HeaderAction {...start} /> : <StartBar />}
    </View>
  );
}
