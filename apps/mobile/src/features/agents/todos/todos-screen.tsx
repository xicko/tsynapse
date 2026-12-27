import { t } from '@lingui/core/macro';
import { RefreshControl } from 'react-native';
import { ScrollView } from 'tamagui';

import { EmptyPage } from '@/components/empty-page';
import { NeedsUpdate } from '@/components/needs-update';
import { PageColumn, spaceBelow } from '@/components/page-column';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';

import { PutAway } from './put-away';
import { TodoList } from './todo-list';
import { useOpenTodos } from './todo-queries';
import { TodosShape } from './todos-shape';

const nothing = {
  title: t`Nothing is left for you`,
  message: t`Questions that can wait, and things to try or to do, come here from your agents.`,
};

export function TodosScreen() {
  const query = useOpenTodos();
  const { refreshing, refresh } = useManualRefresh(query.refetch);
  return (
    <QueryView
      query={query}
      loading={t`Loading the list…`}
      shape={<TodosShape />}
      failed={t`Could not load the list`}
    >
      {(todos) =>
        todos === null ? (
          <NeedsUpdate />
        ) : (
          <ScrollView
            testID="todos"
            bg="$background"
            keyboardShouldPersistTaps="handled"
            contentContainerStyle={{ grow: 1 }}
            refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
          >
            <PageColumn kind="text" grow={1} pt="$2" pb={spaceBelow} gap="$5">
              {todos.length > 0 ? <TodoList todos={todos} grouped /> : <EmptyPage {...nothing} />}
              <PutAway />
            </PageColumn>
          </ScrollView>
        )
      }
    </QueryView>
  );
}
