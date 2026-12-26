import type { ReactElement } from 'react';
import { YStack } from 'tamagui';

import type { ChoiceWords } from '../components/choice-line';
import { RadioGroup, type ChoiceValue, type RadioGroupProps } from '../components/radio-group';
import { Reveal } from '../components/reveal';

import { Radio } from './radio';

export type ListedChoice<Value extends ChoiceValue> = ChoiceWords & {
  readonly value: Value;
  readonly mark?: ReactElement;
  readonly disabled?: boolean;
  readonly gone?: boolean;
};

type ChoiceListProps<Value extends ChoiceValue> = RadioGroupProps<Value> & {
  readonly choices: readonly ListedChoice<Value>[];
};

export function ChoiceList<Value extends ChoiceValue>({
  choices,
  ...group
}: ChoiceListProps<Value>) {
  return (
    <RadioGroup {...group}>
      <YStack>
        {choices.map(({ value, mark, gone, ...words }) => {
          const line = (
            <Radio key={String(value)} {...words} value={value} busy={group.busy === true}>
              {mark}
            </Radio>
          );
          return gone === undefined ? (
            line
          ) : (
            <Reveal key={String(value)} open={!gone}>
              {line}
            </Reveal>
          );
        })}
      </YStack>
    </RadioGroup>
  );
}
