import { EmptyState } from '@tsynapse/ui';
import { RefreshControl } from 'react-native';
import { ScrollView } from 'tamagui';

import { PageColumn, spaceBelow } from '@/components/page-column';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';

import { PutAway } from './put-away';
import { TodoList } from './todo-list';
import { useOpenTodos } from './todo-queries';

const outdated = {
  title: 'The hub needs an update',
  message: 'It runs an older version of tsynapse, which keeps no such list yet.',
};

const nothing = {
  title: 'Nothing is left for you',
  message: 'Questions that can wait, and things to try or to do, come here from your agents.',
};

export function TodosScreen() {
  const query = useOpenTodos();
  const { refreshing, refresh } = useManualRefresh(query.refetch);
  return (
    <QueryView query={query} loading="Loading the list…" failed="Could not load the list">
      {(todos) =>
        todos === null ? (
          <EmptyState {...outdated} />
        ) : (
          <ScrollView
            testID="todos"
            bg="$background"
            keyboardShouldPersistTaps="handled"
            contentContainerStyle={{ grow: 1 }}
            refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
          >
            <PageColumn kind="text" grow={1} pt="$2" pb={spaceBelow} gap="$5">
              {todos.length > 0 ? <TodoList todos={todos} grouped /> : <EmptyState {...nothing} />}
              <PutAway />
            </PageColumn>
          </ScrollView>
        )
      }
    </QueryView>
  );
}
