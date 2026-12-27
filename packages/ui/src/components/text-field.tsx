import type { ComponentProps } from 'react';
import { Input } from 'tamagui';

import { typedLook } from '../theme/typed-look';
import { FieldFrame, useFieldWords, type FieldWords } from './field-frame';
import { useTypedText } from './typed-texts';

type TextFieldProps = Omit<ComponentProps<typeof Input>, 'id' | 'aria-label'> & FieldWords;

export function TextField({
  label,
  hint,
  error,
  disabled = false,
  value,
  ...input
}: TextFieldProps) {
  const words = { label, hint, error };
  const { noteId, said } = useFieldWords(words, { disabled });
  useTypedText(value);
  return (
    <FieldFrame {...words} noteId={noteId} disabled={disabled}>
      <Input
        {...typedLook}
        height="auto"
        minH="$true"
        borderWidth="$line.hairline"
        borderColor={error ? '$danger' : '$borderColor'}
        {...input}
        {...said}
        value={value}
        disabled={disabled}
      />
    </FieldFrame>
  );
}
