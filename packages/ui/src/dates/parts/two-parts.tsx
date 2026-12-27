import { t } from '@lingui/core/macro';
import { useState, type ReactNode } from 'react';
import { YStack } from 'tamagui';

import { ChoiceGroup } from '../../components/choice-group';
import { Swap } from '../../components/swap';
import { KeptRoom } from './kept-room';

export type Side = 'first' | 'second';
type Halves = { readonly first: string | undefined; readonly second: string | undefined };

type HalvesOptions = {
  readonly value: string | undefined;
  readonly between: string;
  readonly onChange: (value: string) => void;
};

export function useHalves({ value, between, onChange }: HalvesOptions) {
  const [draft, setDraft] = useState<Halves>({ first: undefined, second: undefined });
  const [first, second] = value?.split(between) ?? [draft.first, draft.second];
  const change = (part: Partial<Halves>) => {
    const next = { first, second, ...part };
    setDraft(next);
    if (next.first && next.second) onChange(`${next.first}${between}${next.second}`);
  };
  return { first, second, change };
}

type TwoPartsProps = {
  readonly side: Side;
  readonly names: Readonly<Record<Side, string>>;
  readonly onSide: (side: Side) => void;
  readonly children: ReactNode;
};

export function TwoParts({ side, names, onSide, children }: TwoPartsProps) {
  return (
    <YStack gap="$3">
      <ChoiceGroup
        label={t`Now choosing`}
        selected={side}
        choices={[
          { value: 'first', label: names.first },
          { value: 'second', label: names.second },
        ]}
        onSelect={onSide}
      />
      <KeptRoom>
        <Swap quick at={side}>
          {children}
        </Swap>
      </KeptRoom>
    </YStack>
  );
}
