import type { Node } from '@tsynapse/api';
import { Reveal, Text } from '@tsynapse/ui';
import { Waiting } from '@tsynapse/ui/show/waiting';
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
import { View, XStack, YStack } from 'tamagui';

import { inOneLine } from '@/features/devices/names';

type Answers = { readonly round: string; readonly answered: readonly string[] };
type Told = { readonly round: string; readonly id: string };
type Computer = Pick<Node, 'id' | 'displayName'>;

const patience = 10_000;
const nobody: readonly string[] = [];

const Answering = createContext<(Answers & { tell: (told: Told) => void }) | undefined>(undefined);

function heard(before: Answers, { round, id }: Told): Answers {
  const answered = before.round === round ? before.answered : [];
  return answered.includes(id) ? before : { round, answered: [...answered, id] };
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
  renderItem,
  after,
}: InOrderOfAnswersProps<Item>) {
  const idOf = (item: Item) => computerOf(item).id;
  const computers = items.filter(isAsked).map(computerOf);
  const [askedAtFirst] = useState(() => computers.map(({ id }) => id));
  const [answers, tell] = useReducer(heard, { round, answered: [] });
  const [afterShownIn, setAfterShownIn] = useState<string>();
  const answered = answers.round === round ? answers.answered : nobody;
  const answering = useMemo(() => ({ round, answered, tell }), [round, answered]);
  const awaited = computers.filter(({ id }) => !answered.includes(id));
  if (awaited.length === 0 && afterShownIn !== round) setAfterShownIn(round);

  useEffect(() => {
    const timer = setTimeout(() => setAfterShownIn(round), patience);
    return () => clearTimeout(timer);
  }, [round]);

  const inOrder = [
    ...answered.flatMap((id) => items.find((item) => idOf(item) === id) ?? []),
    ...items.filter((item) => !answered.includes(idOf(item))),
  ];
  return (
    <Answering value={answering}>
      <YStack>
        {computers.length > 0 ? (
          <WhoStillLooks {...{ looking, looked, computers, awaited }} />
        ) : null}
        {inOrder.map((item) => (
          <View key={idOf(item)} display={answered.includes(idOf(item)) ? 'flex' : 'none'}>
            <Reveal open={isAsked(item)} appears={!askedAtFirst.includes(idOf(item))}>
              <View pt="$4">{renderItem(item)}</View>
            </Reveal>
          </View>
        ))}
        {afterShownIn === undefined ? null : (
          <YStack display={afterShownIn === round ? 'flex' : 'none'} pt="$5" gap="$5">
            {after}
          </YStack>
        )}
      </YStack>
    </Answering>
  );
}
