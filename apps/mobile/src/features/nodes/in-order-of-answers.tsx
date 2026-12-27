import {
  createContext,
  use,
  useEffect,
  useLayoutEffect,
  useMemo,
  useReducer,
  useState,
  type ReactElement,
  type ReactNode,
} from 'react';

type Answers = {
  readonly round: string;
  readonly order: readonly string[];
  readonly answered: readonly string[];
};
type Told = { readonly round: string; readonly id: string };

const patience = 3_000;

const Answering = createContext<{ round: string; tell: (told: Told) => void } | undefined>(
  undefined,
);

function heard(before: Answers, { round, id }: Told): Answers {
  const answered = before.round === round ? before.answered : [];
  if (answered.includes(id)) return before;
  const now = [...answered, id];
  return {
    round,
    answered: now,
    order: [...now, ...before.order.filter((one) => !now.includes(one))],
  };
}

export function useTellAnswer(id: string, hasAnswered: boolean): void {
  const { round, tell } = use(Answering) ?? {};
  useLayoutEffect(() => {
    if (hasAnswered && round !== undefined) tell?.({ round, id });
  }, [round, tell, id, hasAnswered]);
}

type InOrderOfAnswersProps<Item> = {
  readonly round?: string;
  readonly items: readonly Item[];
  readonly idOf: (item: Item) => string;
  readonly isAsked?: (item: Item) => boolean;
  readonly renderItem: (item: Item) => ReactElement;
  readonly after: ReactNode;
};

export function InOrderOfAnswers<Item>({
  round = '',
  items,
  idOf,
  isAsked = () => true,
  renderItem,
  after,
}: InOrderOfAnswersProps<Item>) {
  const ids = items.map(idOf);
  const [answers, tell] = useReducer(heard, { round, order: ids, answered: [] });
  const [isAfterShown, setAfterShown] = useState(false);
  const answering = useMemo(() => ({ round, tell }), [round]);
  const { order } = answers;
  const answered = answers.round === round ? answers.answered : [];
  const inOrder = [...order, ...ids.filter((id) => !order.includes(id))];
  const isComplete = items.every((item) => !isAsked(item) || answered.includes(idOf(item)));
  if (isComplete && !isAfterShown) setAfterShown(true);

  useEffect(() => {
    const timer = setTimeout(() => setAfterShown(true), patience);
    return () => clearTimeout(timer);
  }, []);

  return (
    <Answering value={answering}>
      {inOrder.flatMap((id) => items.find((item) => idOf(item) === id) ?? []).map(renderItem)}
      {isAfterShown ? after : null}
    </Answering>
  );
}
