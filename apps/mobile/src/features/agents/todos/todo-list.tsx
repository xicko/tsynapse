import type { AgentTodo } from '@tsynapse/api';
import { Text } from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { MovingRowView } from '@/queries/moving-row-view';
import { useMovingRows } from '@/queries/use-moving-rows';
import { useNow } from '@/time/use-now';

import { TodoCard } from './todo-card';
import { groupsOf, inOrder } from './todo-words';

const minute = 60_000;
const atOnce = 40;

type Entry =
  | { readonly key: string; readonly title: string }
  | { readonly key: string; readonly todo: AgentTodo };

type TodoListProps = {
  readonly todos: readonly AgentTodo[];
  readonly grouped?: boolean;
};

const entryOf = (todo: AgentTodo): Entry => ({ key: todo.id, todo });

function entriesOf({ todos, grouped = false }: TodoListProps): readonly Entry[] {
  if (!grouped) return inOrder(todos).map(entryOf);
  return groupsOf(todos).flatMap(({ key, title, todos: items }) => [
    { key: `project ${key}`, title },
    ...items.map(entryOf),
  ]);
}

const todosIn = (entries: readonly Entry[]) => entries.filter((entry) => 'todo' in entry).length;

export function TodoList(props: TodoListProps) {
  const now = useNow(minute);
  const [shown, setShown] = useState(atOnce);
  const entries = entriesOf(props);
  const hidden = todosIn(entries.slice(shown));
  const next = todosIn(entries.slice(shown, shown + atOnce));
  const { rows, markClosed } = useMovingRows({
    rows: entries.slice(0, shown),
    keyOf: ({ key }) => key,
    listId: String(shown),
  });
  return (
    <YStack gap="$3">
      {rows.map(({ key, row, moves }) => (
        <MovingRowView key={key} moves={moves} onClosed={() => markClosed(key)}>
          {'todo' in row ? (
            <TodoCard todo={row.todo} now={now} />
          ) : (
            <Text role="heading" px="$1" pt="$2" fontSize="$2" fontWeight="600" color="$textMuted">
              {row.title}
            </Text>
          )}
        </MovingRowView>
      ))}
      {hidden > 0 ? (
        <ShowMore more={hidden} step={next} onPress={() => setShown(shown + atOnce)} />
      ) : null}
    </YStack>
  );
}
