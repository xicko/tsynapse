import { useId } from 'react';
import { XStack, YStack } from 'tamagui';

import type { Choice, MultiChoiceGroupProps } from '../components/choice-group';
import { FieldNote } from '../components/field-note';

import { Chip } from './chip';

type ChipGroupProps<Value extends string | number> = Omit<
  MultiChoiceGroupProps<Value>,
  'busy' | 'choices' | 'labelShown'
> & { readonly choices: readonly (Choice<Value> & { readonly busy?: boolean })[] };

export function ChipGroup<Value extends string | number>({
  label,
  choices,
  selected,
  onChange,
  disabled = false,
  hint,
  error,
}: ChipGroupProps<Value>) {
  const noteId = useId();
  const change = (value: Value, chosen: boolean) =>
    onChange(chosen ? [...selected, value] : selected.filter((other) => other !== value));
  return (
    <YStack role="group" aria-label={label} aria-describedby={error || hint ? noteId : undefined}>
      <XStack flexWrap="wrap" columnGap="$2">
        {choices.map(({ value, disabled: isOff = false, ...chip }) => (
          <Chip
            key={value}
            {...chip}
            chosen={selected.includes(value)}
            disabled={disabled || isOff}
            onChange={(chosen) => change(value, chosen)}
          />
        ))}
      </XStack>
      <FieldNote id={noteId} hint={hint} error={error} />
    </YStack>
  );
}
