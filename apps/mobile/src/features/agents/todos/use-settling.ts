import type { AgentTodo } from '@tsynapse/api';
import { showToast } from '@tsynapse/ui';

import { useDraft } from '@/drafts/use-draft';
import { momentWords } from '@/features/later/moments';
import { showFailure } from '@/hub/show-failure';

import { hasJustMoved, noteMove } from './just-moved';
import type { LaterTime } from './later-times';
import { useSettleTodo, type Settling } from './todo-queries';
import { takerOf } from './todo-words';

type Answer = Extract<Settling, { readonly how: 'answer' }>['body'];

const isTick = ({ choice, text }: Answer): boolean => choice === undefined && text === undefined;

const comesBack = (until: string): string => momentWords(until, Date.now());

export function useSettling(todo: AgentTodo) {
  const draft = useDraft(`todo ${todo.id}`);
  const taker = takerOf(todo);

  const tell = ({ how, body }: Settling) => {
    if (how === 'answer') {
      showToast({ title: isTick(body) ? 'Done' : 'Sent', message: `It goes to ${taker}.` });
    } else if (body.done) {
      showToast({ title: 'Done', action: { label: 'Undo', onPress: reopen } });
    } else if (body.laterUntil) {
      showToast({
        title: 'Put away',
        message: comesBack(body.laterUntil),
        action: { label: 'Undo', onPress: bringBack },
      });
    }
  };
  const { mutate, isPending, variables } = useSettleTodo(todo, {
    onSettled: (settling) => {
      noteMove();
      if (settling.how === 'answer') draft.forgetIfStill(draft.text);
      tell(settling);
    },
    onError: (error, { how }) => showFailure(how === 'answer' ? 'Not sent' : 'Not saved', error),
  });
  const settle = (settling: Settling) => {
    if (!hasJustMoved()) mutate(settling);
  };
  const reopen = () => mutate({ how: 'change', body: { done: false } });
  const bringBack = () => mutate({ how: 'change', body: { laterUntil: '' } });

  const answered = isPending && variables?.how === 'answer' ? variables.body : undefined;
  return {
    draft,
    isPending,
    taking: answered?.choice,
    isSending: answered?.text !== undefined,
    isTicking: answered
      ? isTick(answered)
      : isPending && variables?.how === 'change' && variables.body.done === true,
    take: (choice: number) => settle({ how: 'answer', body: { choice } }),
    send: () => {
      const text = draft.text.trim();
      if (text) settle({ how: 'answer', body: { text } });
    },
    finish: () =>
      settle(todo.goesOn ? { how: 'answer', body: {} } : { how: 'change', body: { done: true } }),
    dismiss: () => settle({ how: 'change', body: { done: true } }),
    putAway: ({ at }: LaterTime) =>
      settle({ how: 'change', body: { laterUntil: at.toISOString() } }),
    bringBack,
  };
}
