import type { ComponentProps, ReactNode } from 'react';

import { BoxedInput } from '../components/boxed-input';
import { FieldFrame, useFieldWords, type FieldWords } from '../components/field-frame';
import { useTypedText } from '../components/typed-texts';

import { keysOfField } from './parts/keys-of-field';
import { useGrowingField } from './parts/use-growing-field';

type FieldWithEndProps = Omit<
  ComponentProps<typeof BoxedInput>,
  | 'after'
  | 'end'
  | 'id'
  | 'aria-label'
  | 'height'
  | 'maxH'
  | 'minH'
  | 'multiline'
  | 'shrinks'
  | 'value'
> &
  FieldWords & {
    readonly value: string;
    readonly end: ReactNode;
    readonly mostLines?: number;
    readonly labelShown?: boolean;
    readonly isDraft?: boolean;
    readonly onSubmit: () => void;
  };

const severalLines = {
  multiline: true,
  shrinks: true,
  height: 'auto',
  minH: '$true',
  py: '$3',
} as const;

export function FieldWithEnd({
  label,
  labelShown = true,
  hint,
  error,
  disabled = false,
  isDraft = false,
  wrong: isWrong,
  mostLines,
  value,
  onSubmit,
  end,
  ...input
}: FieldWithEndProps) {
  const words = { label, hint, error };
  const wrong = isWrong ?? error !== undefined;
  const { noteId, said } = useFieldWords(words, { wrong, disabled });
  const growing = useGrowingField(value, mostLines);
  const held = useTypedText(isDraft ? undefined : value);
  const lines =
    mostLines === undefined
      ? ({ submitBehavior: 'submit', onSubmitEditing: onSubmit } as const)
      : { ...severalLines, onKeyPress: keysOfField({ onSubmit }), ...growing };
  return (
    <FieldFrame shrinks {...words} noteId={noteId} labelShown={labelShown} disabled={disabled}>
      <BoxedInput
        {...lines}
        {...input}
        {...held}
        {...said}
        wrong={wrong}
        value={value}
        disabled={disabled}
        after={end}
      />
    </FieldFrame>
  );
}
