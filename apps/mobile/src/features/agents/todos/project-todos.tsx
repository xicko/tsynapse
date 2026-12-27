import { plural } from '@lingui/core/macro';
import type { AgentProject } from '@tsynapse/api';
import { ListTodo } from '@tamagui/lucide-icons';
import { Section } from '@tsynapse/ui';
import { ShowMore } from '@tsynapse/ui/show/show-more';
import { useState } from 'react';

import { LatePart } from '@/queries/late-part';

import { TodoList } from './todo-list';
import { useOpenTodos } from './todo-queries';
import { inOrder, todosTitle } from './todo-words';

const few = 3;

export function ProjectTodos({ project }: { readonly project: AgentProject }) {
  const { data, isPending } = useOpenTodos();
  const [all, setAll] = useState(false);
  const todos = inOrder((data ?? []).filter((todo) => todo.projectId === project.id));
  const known = isPending ? (project.todos ?? 0) : todos.length;
  return (
    <LatePart
      isHere={todos.length > 0}
      isExpected={known > 0}
      label={todosTitle}
      detail={plural(known, { one: 'Show # thing', other: 'Show # things' })}
      icon={ListTodo}
      inGap="$5"
    >
      <Section label={todosTitle}>
        <TodoList todos={all ? todos : todos.slice(0, few)} />
        {!all && todos.length > few ? (
          <ShowMore more={todos.length - few} onPress={() => setAll(true)} />
        ) : null}
      </Section>
    </LatePart>
  );
}
