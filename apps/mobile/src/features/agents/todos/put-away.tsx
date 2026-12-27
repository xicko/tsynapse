import { t } from '@lingui/core/macro';
import type { AgentTodo } from '@tsynapse/api';
import { Undo2 } from '@tamagui/lucide-icons';
import { Reveal, Row, withoutPicture } from '@tsynapse/ui';

import { revealHidden } from '@/components/plain-text';
import { momentWords } from '@/features/later/moments';
import { useTellMissing } from '@/queries/missing-parts';
import { useNow } from '@/time/use-now';

import { FoldedList } from '../folded-list';

import { useLaterTodos } from './todo-queries';
import { useSettling } from './use-settling';

const minute = 60_000;

function PutAwayRow({ todo, now }: { readonly todo: AgentTodo; readonly now: number }) {
  const { isPending, bringBack } = useSettling(todo);
  const text = revealHidden(todo.text);
  const until = todo.laterUntil ? momentWords(todo.laterUntil, now) : '';
  return (
    <Row
      title={text}
      detail={until}
      icon={withoutPicture('a list of questions, all the same')}
      label={t`Show now: ${text} It appears again ${until}`}
      trailing={<Undo2 size="$icon.standard" color="$textFaint" />}
      busy={isPending}
      onPress={bringBack}
    />
  );
}

export function PutAway() {
  const now = useNow(minute);
  const query = useLaterTodos(true);
  useTellMissing(query, t`what is hidden until later`);
  const todos = query.data ?? [];
  return (
    <Reveal open={todos.length > 0} inGap="$5">
      <FoldedList title={t`Hidden until later: ${todos.length}`} count={todos.length}>
        {todos.map((todo) => (
          <PutAwayRow key={todo.id} todo={todo} now={now} />
        ))}
      </FoldedList>
    </Reveal>
  );
}
