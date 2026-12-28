import type { ComponentProps } from 'react';
import { Input } from 'tamagui';

import { fieldEdge, typedLook } from '../theme/typed-look';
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
  const held = useTypedText(value);
  return (
    <FieldFrame {...words} noteId={noteId} disabled={disabled}>
      <Input
        {...typedLook}
        height="auto"
        minH="$true"
        {...fieldEdge(Boolean(error))}
        {...input}
        {...held}
        {...said}
        value={value}
        disabled={disabled}
      />
    </FieldFrame>
  );
}
