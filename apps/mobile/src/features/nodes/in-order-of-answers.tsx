import type { Node } from '@tsynapse/api';
import { Reveal, Text } from '@tsynapse/ui';
import { Waiting } from '@tsynapse/ui/show/waiting';
import {
  createContext,
  Fragment,
  use,
  useEffect,
  useLayoutEffect,
  useMemo,
  useReducer,
  useState,
  type ReactElement,
  type ReactNode,
} from 'react';
import { View, XStack, YStack } from 'tamagui';

type Answers = {
  readonly round: string;
  readonly order: readonly string[];
  readonly answered: readonly string[];
  readonly inTime: number | undefined;
  readonly timesLowered: Readonly<Record<string, number>>;
};
type Told = { readonly round: string; readonly id?: string };

const patience = 10_000;
const nobody: readonly string[] = [];

const Answering = createContext<(Answers & { tell: (told: Told) => void }) | undefined>(undefined);

function lowered({ order, timesLowered }: Answers, answered: readonly string[]) {
  const below = order.filter((id) => !answered.includes(id));
  return {
    order: [...answered, ...below],
    timesLowered: {
      ...timesLowered,
      ...Object.fromEntries(below.map((id) => [id, (timesLowered[id] ?? 0) + 1])),
    },
  };
}

function heard(before: Answers, { round, id }: Told): Answers {
  const isSameRound = before.round === round;
  const answered = isSameRound ? before.answered : [];
  const inTime = isSameRound ? before.inTime : undefined;
  if (id === undefined) {
    if (answered.length === 0) return before;
    return { round, answered, inTime: answered.length, ...lowered(before, answered) };
  }
  if (answered.includes(id)) return before;
  const now = [...answered, id];
  return { round, answered: now, inTime, ...lowered(before, now) };
}

export function useTellAnswer(id: string, hasAnswered: boolean): boolean {
  const { round, answered = [], tell } = use(Answering) ?? {};
  useLayoutEffect(() => {
    if (hasAnswered && round !== undefined) tell?.({ round, id });
  }, [round, tell, id, hasAnswered]);
  return hasAnswered || answered.includes(id);
}

type LooksProps = {
  readonly looking: string;
  readonly looked: string;
  readonly computers: readonly Computer[];
  readonly awaited: readonly Computer[];
};

function WhoStillLooks({ looking, looked, computers, awaited }: LooksProps) {
  const isDone = awaited.length === 0;
  const howMany = `${computers.length} ${computers.length === 1 ? 'computer' : 'computers'}`;
  const names = awaited.map(({ displayName }) => displayName);
  return (
    <XStack items="center" gap="$2" px="$1" minH="$6">
      <Text role="status" flex={1} fontSize="$2" color="$textMuted" numberOfLines={1}>
        {isDone ? `${looked} ${howMany}` : `${looking} ${inOneLine(names)}…`}
      </Text>
      {isDone ? null : <Waiting />}
    </XStack>
  );
}

type InOrderOfAnswersProps<Item> = Pick<LooksProps, 'looking' | 'looked'> & {
  readonly round?: string;
  readonly items: readonly Item[];
  readonly computerOf: (item: Item) => Computer;
  readonly isAsked?: (item: Item) => boolean;
  readonly renderQuestion: (item: Item) => ReactElement;
  readonly renderItem: (item: Item) => ReactElement;
  readonly after: ReactNode;
};

export function InOrderOfAnswers<Item>({
  looking,
  looked,
  round = '',
  items,
  computerOf,
  isAsked = () => true,
  renderQuestion,
  renderItem,
  after,
}: InOrderOfAnswersProps<Item>) {
  const ids = items.map(idOf);
  const [answers, tell] = useReducer(heard, {
    round,
    order: ids,
    answered: [],
    inTime: undefined,
    timesLowered: {},
  });
  const [isAfterShown, setAfterShown] = useState(false);
  const answering = useMemo(() => ({ round, tell }), [round]);
  const { order, timesLowered } = answers;
  const isThisRound = answers.round === round;
  const answered = isThisRound ? answers.answered : [];
  const inTime = isThisRound ? answers.inTime : undefined;
  const inOrder = [...order, ...ids.filter((id) => !order.includes(id))];
  const isComplete = items.every((item) => !isAsked(item) || answered.includes(idOf(item)));
  if (isComplete && !isAfterShown) setAfterShown(true);

  useEffect(() => {
    if (isAfterShown) return undefined;
    const timer = setTimeout(() => {
      tell({ round });
      setAfterShown(true);
    }, patience);
    return () => clearTimeout(timer);
  }, [round, isAfterShown]);

  const drawn = (part: readonly string[]) =>
    part
      .flatMap((id) => items.find((item) => idOf(item) === id) ?? [])
      .map((item) => (
        <Fragment key={`${idOf(item)} ${timesLowered[idOf(item)] ?? 0}`}>
          {renderItem(item)}
        </Fragment>
      ));

  const inOrder = [
    ...answered.flatMap((id) => items.find((item) => idOf(item) === id) ?? []),
    ...items.filter((item) => !answered.includes(idOf(item))),
  ];
  return (
    <Answering value={answering}>
      {items.filter(isAsked).map((item) => (
        <Fragment key={idOf(item)}>{renderQuestion(item)}</Fragment>
      ))}
      {[
        ...drawn(inOrder.slice(0, inTime)),
        isAfterShown ? <Fragment key="after">{after}</Fragment> : null,
        ...drawn(inOrder.slice(inTime ?? inOrder.length)),
      ]}
    </Answering>
  );
}
