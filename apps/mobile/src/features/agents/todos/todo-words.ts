import { plural } from '@lingui/core/macro';
import type { AgentTodo } from '@tsynapse/api';

import { revealHidden } from '../text/plain-text';

export const todosTitle = 'Left for you';

export const leftWords = (count: number): string =>
  plural(count, { one: '# thing left for you', other: '# things left for you' });

export const kindWords = { question: 'Question', try: 'To try', do: 'To do' } as const;

const kindOrder = ['question', 'do', 'try'] as const;

export function authorOf({
  role,
  sessionTitle,
  projectName,
}: Pick<AgentTodo, 'role' | 'sessionTitle' | 'projectName'>): string | undefined {
  if (role === 'manager') return 'Manager';
  return sessionTitle === projectName ? undefined : revealHidden(sessionTitle);
}

export function takerOf(todo: AgentTodo): string {
  return todo.role === 'manager' ? 'the manager' : revealHidden(todo.sessionTitle);
}

export function inOrder(todos: readonly AgentTodo[]): readonly AgentTodo[] {
  return [...todos].sort(
    (left, right) =>
      kindOrder.indexOf(left.kind) - kindOrder.indexOf(right.kind) ||
      Date.parse(right.createdAt) - Date.parse(left.createdAt),
  );
}

type TodoGroup = {
  readonly key: string;
  readonly title: string;
  readonly todos: readonly AgentTodo[];
};

export function groupsOf(todos: readonly AgentTodo[]): readonly TodoGroup[] {
  const groups = new Map<string, AgentTodo[]>();
  for (const todo of todos) {
    const key = todo.projectId ?? todo.sessionId;
    groups.set(key, [...(groups.get(key) ?? []), todo]);
  }
  return [...groups].flatMap(([key, items]) => {
    const [first] = items;
    if (!first) return [];
    const title = revealHidden(first.projectName ?? first.sessionTitle);
    return [{ key, title, todos: inOrder(items) }];
  });
}
