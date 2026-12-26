import { Button, FadeIn, Section } from '@tsynapse/ui';
import { useState } from 'react';

import { TodoList } from './todo-list';
import { useOpenTodos } from './todo-queries';
import { inOrder, todosTitle } from './todo-words';

const few = 3;

export function ProjectTodos({ projectId }: { readonly projectId: string }) {
  const { data } = useOpenTodos();
  const [all, setAll] = useState(false);
  const todos = inOrder((data ?? []).filter((todo) => todo.projectId === projectId));
  if (todos.length === 0) return null;
  return (
    <FadeIn>
      <Section label={todosTitle}>
        <TodoList todos={all ? todos : todos.slice(0, few)} />
        {!all && todos.length > few ? (
          <Button onPress={() => setAll(true)}>{`Show all ${todos.length}`}</Button>
        ) : null}
      </Section>
    </FadeIn>
  );
}
