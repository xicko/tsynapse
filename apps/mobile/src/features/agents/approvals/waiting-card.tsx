import type { AgentApproval } from '@tsynapse/api';
import { Reveal, useAwake } from '@tsynapse/ui';
import { useEffect, useState } from 'react';
import { View } from 'tamagui';

import { ApprovalCard } from './approval-card';
import { useApproval } from './approval-queries';

const readFor = 1_200;
const unseenFor = 10_000;
const foldsFor = 400;

type CardProps = {
  readonly asked: AgentApproval;
  readonly waits: boolean;
  readonly onGone: (id: string) => void;
};

function Card({ asked, waits, onGone }: CardProps) {
  const { data = asked, isError } = useApproval(asked.id, !waits);
  const isAwake = useAwake();
  const [isOver, setIsOver] = useState(false);
  const approval = waits ? asked : data;
  const mayLeave = isAwake && (isError || approval.status !== 'pending');

  useEffect(() => {
    if (waits) return undefined;
    const timer = setTimeout(() => setIsOver(true), mayLeave ? readFor : unseenFor);
    return () => clearTimeout(timer);
  }, [waits, mayLeave]);

  useEffect(() => {
    if (!isOver) return undefined;
    const timer = setTimeout(() => onGone(asked.id), foldsFor);
    return () => clearTimeout(timer);
  }, [isOver, onGone, asked.id]);

  return (
    <Reveal open={!isOver}>
      <View pointerEvents={waits ? 'auto' : 'none'} aria-live={waits ? 'off' : 'polite'}>
        <ApprovalCard approval={approval} isClosed={!waits} />
      </View>
    </Reveal>
  );
}

export function WaitingCard({ approval }: { readonly approval: AgentApproval | undefined }) {
  const [cards, setCards] = useState<readonly AgentApproval[]>(approval ? [approval] : []);
  if (approval && !cards.includes(approval)) {
    setCards([...cards.filter(({ id }) => id !== approval.id), approval]);
  }
  const [forget] = useState(
    () => (gone: string) => setCards((before) => before.filter(({ id }) => id !== gone)),
  );
  return cards.map((card) => (
    <Card key={card.id} asked={card} waits={card.id === approval?.id} onGone={forget} />
  ));
}
